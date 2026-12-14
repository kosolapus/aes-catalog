// Package service implements the shared runtime skeleton from E00-F05:
// observability endpoints (/healthz, /readyz, /metrics), graceful shutdown
// on SIGINT/SIGTERM and ordered shutdown hooks. Every cmd/<svc>/main.go
// builds on this package.
package service

import (
	"context"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"log/slog"

	"github.com/aes-platform/aes/pkg/logging"
	"github.com/aes-platform/aes/pkg/observability"
)

// Options configures a Service.
type Options struct {
	Name     string
	HTTPAddr string // probe/metrics listen address, default :8080
	LogLevel string
	// OTLPEndpoint enables trace export when set.
	OTLPEndpoint string
}

// Service is a runnable unit with lifecycle management.
type Service struct {
	opts Options
	log  *slog.Logger

	mu    sync.Mutex
	obs   *observability.Obs
	hooks []func(context.Context) error
	stop  chan struct{}
	once  sync.Once
}

// New creates a Service; call Run to start it.
func New(opts Options) *Service {
	if opts.HTTPAddr == "" {
		opts.HTTPAddr = ":8080"
	}
	return &Service{
		opts: opts,
		log:  logging.New(opts.LogLevel, opts.Name),
		stop: make(chan struct{}),
	}
}

// Logger returns the service logger.
func (s *Service) Logger() *slog.Logger { return s.log }

// Obs returns observability components; valid after Run started.
func (s *Service) Obs() *observability.Obs {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.obs
}

// Addr returns the probe/metrics HTTP address once listening, else "".
func (s *Service) Addr() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.obs == nil {
		return ""
	}
	return s.obs.Addr()
}

// OnShutdown registers a hook executed during graceful shutdown, in
// registration order.
func (s *Service) OnShutdown(hook func(context.Context) error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.hooks = append(s.hooks, hook)
}

// Stop triggers graceful shutdown programmatically.
func (s *Service) Stop() {
	s.once.Do(func() { close(s.stop) })
}

// Start initializes observability endpoints without blocking. Use it when
// wiring needs the metrics registry before Wait; Run calls it implicitly.
func (s *Service) Start() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.obs != nil {
		return nil
	}
	obs, err := observability.Init(observability.Config{
		ServiceName:  s.opts.Name,
		HTTPAddr:     s.opts.HTTPAddr,
		OTLPEndpoint: s.opts.OTLPEndpoint,
	})
	if err != nil {
		return err
	}
	s.obs = obs
	s.log.Info("service started", "addr", obs.Addr())
	return nil
}

// Run starts observability endpoints and blocks until SIGINT/SIGTERM,
// Stop() or ctx cancellation, then runs shutdown hooks.
func (s *Service) Run(ctx context.Context) error {
	if err := s.Start(); err != nil {
		return err
	}
	s.mu.Lock()
	obs := s.obs
	s.mu.Unlock()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(sigCh)

	select {
	case sig := <-sigCh:
		s.log.Info("signal received", "signal", sig.String())
	case <-s.stop:
		s.log.Info("stop requested")
	case <-ctx.Done():
		s.log.Info("context cancelled")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	s.mu.Lock()
	hooks := append([]func(context.Context) error{}, s.hooks...)
	s.mu.Unlock()

	var firstErr error
	for _, hook := range hooks {
		if err := hook(shutdownCtx); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	if err := obs.Shutdown(shutdownCtx); err != nil && firstErr == nil {
		firstErr = err
	}
	s.log.Info("service stopped")
	return firstErr
}
