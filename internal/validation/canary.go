package validation

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	eventsv1 "github.com/aes-platform/aes/gen/events/v1"
)

// ArtifactUsage is a live metrics snapshot for canary decisions.
type ArtifactUsage struct {
	ErrorRate    float64
	UsageCount   int64
	AvgLatencyMs int64
}

// MetricsSource reports live artifact usage metrics for canary decisions;
// backed by the repository metrics columns (fed from agent traces).
type MetricsSource interface {
	ArtifactMetrics(ctx context.Context, artifactID string) (ArtifactUsage, error)
}

// CanaryConfig tunes canary thresholds (E06-F02, ADR-009).
type CanaryConfig struct {
	MinUsage     int64   // uses required before promotion; default 50
	MaxErrorRate float64 // rollback above this; default 0.05
	MaxLatencyMs int64   // rollback above this avg latency; default 2000
}

// Canary implements instant EXPERIMENTAL publishing with monitoring.
type Canary struct {
	status  *StatusPublisher
	metrics MetricsSource
	cfg     CanaryConfig
	log     *slog.Logger

	mu       sync.Mutex
	watching map[string]bool
}

// NewCanary wires the validator; log may be nil.
func NewCanary(pub Publisher, metrics MetricsSource, cfg CanaryConfig, log *slog.Logger) *Canary {
	if log == nil {
		log = slog.Default()
	}
	if cfg.MinUsage <= 0 {
		cfg.MinUsage = 50
	}
	if cfg.MaxErrorRate <= 0 {
		cfg.MaxErrorRate = 0.05
	}
	if cfg.MaxLatencyMs <= 0 {
		cfg.MaxLatencyMs = 2000
	}
	return &Canary{
		status:   NewStatusPublisher(pub),
		metrics:  metrics,
		cfg:      cfg,
		log:      log,
		watching: map[string]bool{},
	}
}

// Start publishes the artifact as EXPERIMENTAL immediately (E06-F02-T01).
func (c *Canary) Start(ctx context.Context, artifactID string) error {
	if err := c.status.PublishValidated(ctx, artifactID,
		eventsv1.ArtifactStatus_ARTIFACT_STATUS_EXPERIMENTAL, ModeCanary, "canary start"); err != nil {
		return fmt.Errorf("publish validated: %w", err)
	}
	if err := c.status.PublishPublished(ctx, artifactID,
		eventsv1.ArtifactStatus_ARTIFACT_STATUS_EXPERIMENTAL); err != nil {
		return fmt.Errorf("publish published: %w", err)
	}
	c.mu.Lock()
	c.watching[artifactID] = true
	c.mu.Unlock()
	c.log.InfoContext(ctx, "canary started", "artifact_id", artifactID)
	return nil
}

// RunMonitor periodically checks all watched canaries until ctx is
// cancelled; decided artifacts leave the watch set (E06-F02-T02).
func (c *Canary) RunMonitor(ctx context.Context, every time.Duration) {
	ticker := time.NewTicker(every)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			c.mu.Lock()
			ids := make([]string, 0, len(c.watching))
			for id := range c.watching {
				ids = append(ids, id)
			}
			c.mu.Unlock()

			for _, id := range ids {
				decided, err := c.Check(ctx, id)
				if err != nil {
					c.log.ErrorContext(ctx, "canary check failed", "artifact_id", id, "err", err)
					continue
				}
				if decided {
					c.mu.Lock()
					delete(c.watching, id)
					c.mu.Unlock()
				}
			}
		}
	}
}

// Check evaluates canary metrics once (E06-F02-T02). Returns true when a
// final decision (promotion or rollback) was made. Rollback triggers on
// either an error-rate or a latency breach (ADR-009).
func (c *Canary) Check(ctx context.Context, artifactID string) (bool, error) {
	usage, err := c.metrics.ArtifactMetrics(ctx, artifactID)
	if err != nil {
		return false, fmt.Errorf("canary metrics: %w", err)
	}

	if usage.ErrorRate > c.cfg.MaxErrorRate {
		reason := fmt.Sprintf("canary rollback: error rate %.2f > %.2f", usage.ErrorRate, c.cfg.MaxErrorRate)
		if err := c.status.PublishDeprecated(ctx, artifactID, reason); err != nil {
			return false, err
		}
		c.log.WarnContext(ctx, "canary rolled back", "artifact_id", artifactID, "error_rate", usage.ErrorRate)
		return true, nil
	}

	// Latency breaches only count once real traffic was observed.
	if usage.UsageCount > 0 && usage.AvgLatencyMs > c.cfg.MaxLatencyMs {
		reason := fmt.Sprintf("canary rollback: avg latency %dms > %dms", usage.AvgLatencyMs, c.cfg.MaxLatencyMs)
		if err := c.status.PublishDeprecated(ctx, artifactID, reason); err != nil {
			return false, err
		}
		c.log.WarnContext(ctx, "canary rolled back", "artifact_id", artifactID, "avg_latency_ms", usage.AvgLatencyMs)
		return true, nil
	}

	if usage.UsageCount >= c.cfg.MinUsage {
		if err := c.status.PublishValidated(ctx, artifactID,
			eventsv1.ArtifactStatus_ARTIFACT_STATUS_VERIFIED, ModeCanary,
			fmt.Sprintf("canary promoted after %d uses", usage.UsageCount)); err != nil {
			return false, err
		}
		c.log.InfoContext(ctx, "canary promoted", "artifact_id", artifactID, "usage", usage.UsageCount)
		return true, nil
	}

	return false, nil
}
