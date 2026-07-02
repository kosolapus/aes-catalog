package interceptor

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"google.golang.org/protobuf/proto"

	eventsv1 "github.com/aes-platform/aes/gen/events/v1"
	"github.com/aes-platform/aes/pkg/kafka"
)

// Publisher is the Kafka producer surface for candidates.
type Publisher interface {
	Publish(ctx context.Context, topic, key string, msg proto.Message) error
}

// Decision is the dedup verdict for a candidate (E05-F05).
type Decision struct {
	// Duplicate: identical content already stored — skip publishing.
	Duplicate bool
	// MergeIntoID/Name: a semantically similar artifact exists; the
	// candidate must be published as an update to it, not as a new one.
	MergeIntoID   string
	MergeIntoName string
}

// DedupChecker decides whether a candidate duplicates or overlaps an
// existing artifact (E05-F05). The production implementation searches the
// repository by embedding similarity.
type DedupChecker interface {
	Check(ctx context.Context, c *eventsv1.ArtifactCandidate) (Decision, error)
}

// MetadataValidator checks a synthesized candidate against the ontology
// schema registry (TRS §4.3: candidates are produced in the ontology
// format). Non-empty violations block publishing.
type MetadataValidator interface {
	ValidateCandidate(ctx context.Context, c *eventsv1.ArtifactCandidate) ([]string, error)
}

// EngineConfig tunes the mining engine.
type EngineConfig struct {
	Publisher      Publisher
	Dedup          DedupChecker
	Ontology       MetadataValidator // optional
	NgramSize      int               // default 3
	Threshold      int               // default 5
	SessionTimeout time.Duration     // default 5m
}

// Engine glues aggregation, mining, synthesis, dedup and publishing
// (E05-F08).
type Engine struct {
	cfg EngineConfig
	agg *Aggregator
	acc *Accumulator
	log *slog.Logger
}

// NewEngine wires the engine; log may be nil.
func NewEngine(cfg EngineConfig, log *slog.Logger) *Engine {
	if log == nil {
		log = slog.Default()
	}
	if cfg.NgramSize <= 0 {
		cfg.NgramSize = 3
	}
	if cfg.Threshold <= 0 {
		cfg.Threshold = 5
	}
	if cfg.SessionTimeout <= 0 {
		cfg.SessionTimeout = 5 * time.Minute
	}
	return &Engine{
		cfg: cfg,
		agg: NewAggregator(cfg.SessionTimeout),
		acc: NewAccumulator(cfg.NgramSize, cfg.Threshold),
		log: log,
	}
}

// HandleTraceEvent ingests one agent.trace.completed payload.
func (e *Engine) HandleTraceEvent(ctx context.Context, payload []byte) error {
	var ev eventsv1.TraceEvent
	if err := kafka.Decode(payload, &ev); err != nil {
		return fmt.Errorf("decode trace event: %w", err)
	}
	if ev.GetSessionId() == "" || ev.GetToolName() == "" {
		return fmt.Errorf("trace event %s missing session_id/tool_name", ev.GetEventId())
	}
	call := Call{Tool: ev.GetToolName(), LatencyMs: ev.GetLatencyMs()}
	if p := ev.GetInputParams(); p != nil {
		call.Args = p.AsMap()
	}
	e.agg.Add(ev.GetSessionId(), call)
	return nil
}

// HandleFeedback ingests projection.feedback and boosts selected tools
// (E05-F07).
func (e *Engine) HandleFeedback(ctx context.Context, payload []byte) error {
	var ev eventsv1.ProjectionFeedback
	if err := kafka.Decode(payload, &ev); err != nil {
		return fmt.Errorf("decode feedback: %w", err)
	}
	if tool := ev.GetSelectedToolId(); tool != "" {
		e.acc.Boost(tool)
	}
	return nil
}

// MineCompleted drains completed sessions, mines patterns and publishes
// new candidates. Called periodically by RunMiner.
func (e *Engine) MineCompleted(ctx context.Context, now time.Time) {
	for _, session := range e.agg.Completed(now) {
		for _, pattern := range e.acc.Add(session) {
			e.publishCandidate(ctx, pattern)
		}
	}
}

func (e *Engine) publishCandidate(ctx context.Context, p ReadyPattern) {
	candidate := BuildCandidate(p)

	if e.cfg.Ontology != nil {
		violations, err := e.cfg.Ontology.ValidateCandidate(ctx, candidate)
		switch {
		case err != nil:
			e.log.WarnContext(ctx, "ontology validation unavailable, publishing anyway", "err", err)
		case len(violations) > 0:
			e.log.WarnContext(ctx, "candidate rejected by ontology schema",
				"name", candidate.GetName(), "violations", violations)
			return
		}
	}

	if e.cfg.Dedup != nil {
		decision, err := e.cfg.Dedup.Check(ctx, candidate)
		switch {
		case err != nil:
			e.log.WarnContext(ctx, "dedup check failed, publishing anyway", "err", err)
		case decision.Duplicate:
			e.log.InfoContext(ctx, "candidate deduplicated", "name", candidate.GetName())
			return
		case decision.MergeIntoID != "":
			// Redirect the candidate onto the similar artifact: the
			// repository upsert path bumps its version with the new
			// content (E05-F05: similarity > threshold → update).
			e.log.InfoContext(ctx, "candidate merged into existing artifact",
				"candidate", candidate.GetName(), "target", decision.MergeIntoName)
			if prov := candidate.GetProvenance(); prov != nil {
				prov.ParentArtifacts = append(prov.ParentArtifacts, decision.MergeIntoID)
			}
			candidate.ArtifactId = decision.MergeIntoID
			candidate.Name = decision.MergeIntoName
		}
	}

	if err := e.cfg.Publisher.Publish(ctx, kafka.TopicArtifactCandidateCreated,
		candidate.GetArtifactId(), candidate); err != nil {
		e.log.ErrorContext(ctx, "candidate publish failed", "err", err, "name", candidate.GetName())
		return
	}
	e.log.InfoContext(ctx, "candidate published",
		"name", candidate.GetName(),
		"type", candidate.GetType().String(),
		"risk", candidate.GetRiskLevel().String(),
		"occurrences", p.Occurrences)
}

// RunMiner triggers mining on a ticker until ctx is cancelled.
func (e *Engine) RunMiner(ctx context.Context, every time.Duration) {
	ticker := time.NewTicker(every)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-ticker.C:
			e.MineCompleted(ctx, now)
		}
	}
}
