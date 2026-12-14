// Package observability wires the three pillars from ADR-011 into a single
// Init/Shutdown pair: OpenTelemetry tracing, a Prometheus registry with an
// HTTP /metrics endpoint, and /healthz + /readyz probes.
package observability

import (
	"context"
	"errors"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"

	"go.opentelemetry.io/otel/sdk/resource"
	semconv "go.opentelemetry.io/otel/semconv/v1.24.0"
)

// Config controls observability initialization.
type Config struct {
	ServiceName string
	// HTTPAddr is the listen address for /metrics, /healthz, /readyz.
	// Use host:0 to pick a free port (tests).
	HTTPAddr string
	// OTLPEndpoint enables trace export when non-empty (host:port).
	OTLPEndpoint string
}

// ReadinessCheck reports readiness of one dependency.
type ReadinessCheck func(ctx context.Context) error

// Obs holds initialized observability components.
type Obs struct {
	tp       *sdktrace.TracerProvider
	registry *prometheus.Registry
	server   *http.Server
	listener net.Listener

	mu     sync.RWMutex
	checks map[string]ReadinessCheck
}

// Init sets up tracing, metrics and probe endpoints. The HTTP server starts
// immediately in a background goroutine.
func Init(cfg Config) (*Obs, error) {
	o := &Obs{
		registry: prometheus.NewRegistry(),
		checks:   map[string]ReadinessCheck{},
	}
	o.registry.MustRegister(collectors.NewGoCollector())

	res := resource.NewSchemaless(semconv.ServiceName(cfg.ServiceName))

	opts := []sdktrace.TracerProviderOption{sdktrace.WithResource(res)}
	if cfg.OTLPEndpoint != "" {
		exp, err := otlptracegrpc.New(context.Background(),
			otlptracegrpc.WithEndpoint(cfg.OTLPEndpoint),
			otlptracegrpc.WithInsecure(),
		)
		if err != nil {
			return nil, err
		}
		opts = append(opts, sdktrace.WithBatcher(exp))
	}
	o.tp = sdktrace.NewTracerProvider(opts...)

	mux := http.NewServeMux()
	mux.Handle("/metrics", promhttp.HandlerFor(o.registry, promhttp.HandlerOpts{}))
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	mux.HandleFunc("/readyz", func(w http.ResponseWriter, r *http.Request) {
		o.mu.RLock()
		defer o.mu.RUnlock()
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		for name, check := range o.checks {
			if err := check(ctx); err != nil {
				http.Error(w, name+": "+err.Error(), http.StatusServiceUnavailable)
				return
			}
		}
		w.WriteHeader(http.StatusOK)
	})

	addr := cfg.HTTPAddr
	if addr == "" {
		addr = ":8080"
	}
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, err
	}
	o.listener = ln
	o.server = &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	go func() {
		if err := o.server.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			// server crash is surfaced via failing probes
			_ = err
		}
	}()

	return o, nil
}

// Addr returns the actual listen address (useful with port 0).
func (o *Obs) Addr() string {
	return o.listener.Addr().String()
}

// Tracer returns a named tracer from the initialized provider.
func (o *Obs) Tracer(name string) trace.Tracer {
	return o.tp.Tracer(name)
}

// Registry exposes the Prometheus registry for custom collectors.
func (o *Obs) Registry() *prometheus.Registry {
	return o.registry
}

// NewCounter registers and returns a new counter.
func (o *Obs) NewCounter(name, help string) prometheus.Counter {
	c := prometheus.NewCounter(prometheus.CounterOpts{Name: name, Help: help})
	o.registry.MustRegister(c)
	return c
}

// NewHistogram registers and returns a new histogram with default buckets.
func (o *Obs) NewHistogram(name, help string) prometheus.Histogram {
	h := prometheus.NewHistogram(prometheus.HistogramOpts{Name: name, Help: help})
	o.registry.MustRegister(h)
	return h
}

// AddReadinessCheck registers a dependency check evaluated on /readyz.
func (o *Obs) AddReadinessCheck(name string, check ReadinessCheck) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.checks[name] = check
}

// Shutdown stops the HTTP server and flushes traces.
func (o *Obs) Shutdown(ctx context.Context) error {
	err := o.server.Shutdown(ctx)
	if tpErr := o.tp.Shutdown(ctx); tpErr != nil && err == nil {
		err = tpErr
	}
	return err
}
