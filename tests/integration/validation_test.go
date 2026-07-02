package integration

import (
	"context"
	"database/sql"
	"testing"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	_ "github.com/lib/pq"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/structpb"

	eventsv1 "github.com/aes-platform/aes/gen/events/v1"
	validationv1 "github.com/aes-platform/aes/gen/validation/v1"
	"github.com/aes-platform/aes/internal/repository"
	"github.com/aes-platform/aes/internal/validation"
	"github.com/aes-platform/aes/migrations"
	"github.com/aes-platform/aes/pkg/kafka"
	"github.com/aes-platform/aes/pkg/testutil"
)

// syncPublisher applies validation events straight to the repository event
// handler, emulating the Kafka round-trip synchronously for test purposes.
type syncPublisher struct {
	handler    *repository.EventHandler
	candidates []*eventsv1.ArtifactCandidate
}

func (s *syncPublisher) Publish(ctx context.Context, topic, _ string, msg proto.Message) error {
	data, err := proto.Marshal(msg)
	if err != nil {
		return err
	}
	switch topic {
	case kafka.TopicArtifactValidated:
		return s.handler.HandleValidated(ctx, data)
	case kafka.TopicArtifactCandidateCreated:
		s.candidates = append(s.candidates, proto.Clone(msg).(*eventsv1.ArtifactCandidate))
		return s.handler.HandleCandidateCreated(ctx, data)
	case kafka.TopicArtifactPublished, kafka.TopicArtifactDeprecated:
		// Status already applied via artifact.validated in these tests.
		return nil
	default:
		return nil
	}
}

func setupValidation(t *testing.T) (*validation.Orchestrator, *validation.ReviewQueue, *repository.Store) {
	orch, queue, store, _ := setupValidationWithPub(t)
	return orch, queue, store
}

func setupValidationWithPub(t *testing.T) (*validation.Orchestrator, *validation.ReviewQueue, *repository.Store, *syncPublisher) {
	t.Helper()
	dsn := testutil.StartPostgres(t)

	src, _ := iofs.New(migrations.FS, ".")
	m, err := migrate.NewWithSourceInstance("iofs", src, dsn)
	if err != nil {
		t.Fatal(err)
	}
	if err := m.Up(); err != nil {
		t.Fatal(err)
	}
	m.Close()

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })

	store := repository.NewStore(db)
	handler := repository.NewEventHandler(store, nil)
	pub := &syncPublisher{handler: handler}

	canary := validation.NewCanary(pub, staticMetrics{}, validation.CanaryConfig{}, nil)
	mocks := validation.NewMockTools()
	mocks.Respond("fetch", map[string]any{"ok": true})
	mocks.Respond("parse", map[string]any{"ok": true})
	sandbox := validation.NewSandbox(validation.NewLocalRunner(mocks, nil), nil)
	queue := validation.NewReviewQueue(db)
	orch := validation.NewOrchestrator(canary, sandbox, queue, pub, nil)
	return orch, queue, store, pub
}

type staticMetrics struct{}

func (staticMetrics) ArtifactMetrics(context.Context, string) (validation.ArtifactUsage, error) {
	return validation.ArtifactUsage{}, nil
}

func seedCandidate(t *testing.T, store *repository.Store, name string, risk eventsv1.RiskLevel, tools ...string) *eventsv1.ArtifactCandidate {
	t.Helper()
	steps := make([]any, len(tools))
	for i, tool := range tools {
		steps[i] = map[string]any{"tool": tool}
	}
	content, _ := structpb.NewStruct(map[string]any{"steps": steps})
	c := &eventsv1.ArtifactCandidate{
		EventId:   name + "-ev",
		Type:      eventsv1.ArtifactType_ARTIFACT_TYPE_SKILL,
		RiskLevel: risk,
		Name:      name,
		Content:   content,
	}

	// Candidate must already exist as DRAFT in the repository (E02 write
	// path runs before validation).
	a, err := store.Upsert(context.Background(), repository.Artifact{
		Name:    name,
		Type:    repository.TypeSkill,
		Status:  repository.StatusDraft,
		Content: map[string]any{"steps": steps},
	})
	if err != nil {
		t.Fatal(err)
	}
	c.ArtifactId = a.ID
	return c
}

// TestIntegrationCanaryFlow covers E06-AC-2: low risk → instant EXPERIMENTAL.
func TestIntegrationCanaryFlow(t *testing.T) {
	orch, _, store := setupValidation(t)
	ctx := context.Background()

	c := seedCandidate(t, store, "low-risk-skill", eventsv1.RiskLevel_RISK_LEVEL_LOW, "fetch", "parse")
	data, _ := proto.Marshal(c)
	if err := orch.HandleCandidate(ctx, data); err != nil {
		t.Fatal(err)
	}

	a, err := store.Get(ctx, c.GetArtifactId())
	if err != nil {
		t.Fatal(err)
	}
	if a.Status != repository.StatusExperimental {
		t.Errorf("status = %s, want experimental", a.Status)
	}
}

// TestIntegrationSandboxPassAndFail covers E06-AC-4/5.
func TestIntegrationSandboxPassAndFail(t *testing.T) {
	orch, _, store := setupValidation(t)
	ctx := context.Background()

	// Pass: all tools mocked.
	pass := seedCandidate(t, store, "medium-ok", eventsv1.RiskLevel_RISK_LEVEL_MEDIUM, "fetch", "parse")
	data, _ := proto.Marshal(pass)
	if err := orch.HandleCandidate(ctx, data); err != nil {
		t.Fatal(err)
	}
	a, _ := store.Get(ctx, pass.GetArtifactId())
	if a.Status != repository.StatusVerified {
		t.Errorf("pass status = %s, want verified", a.Status)
	}

	// Fail: unknown tool in steps.
	fail := seedCandidate(t, store, "medium-bad", eventsv1.RiskLevel_RISK_LEVEL_MEDIUM, "fetch", "unknown_tool")
	data, _ = proto.Marshal(fail)
	if err := orch.HandleCandidate(ctx, data); err != nil {
		t.Fatal(err)
	}
	a, _ = store.Get(ctx, fail.GetArtifactId())
	if a.Status != repository.StatusRejected {
		t.Errorf("fail status = %s, want rejected", a.Status)
	}
}

// TestIntegrationHumanReviewFlow covers E06-AC-6/8: high risk → queue →
// approve → APPROVED; reject → REJECTED.
func TestIntegrationHumanReviewFlow(t *testing.T) {
	orch, queue, store := setupValidation(t)
	ctx := context.Background()

	approveMe := seedCandidate(t, store, "high-approve", eventsv1.RiskLevel_RISK_LEVEL_HIGH, "delete_records")
	rejectMe := seedCandidate(t, store, "high-reject", eventsv1.RiskLevel_RISK_LEVEL_HIGH, "purge_all")

	for _, c := range []*eventsv1.ArtifactCandidate{approveMe, rejectMe} {
		data, _ := proto.Marshal(c)
		if err := orch.HandleCandidate(ctx, data); err != nil {
			t.Fatal(err)
		}
	}

	pending, err := queue.ListPending(ctx, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(pending) != 2 {
		t.Fatalf("pending = %d, want 2", len(pending))
	}

	// Review card sanity (E06-AC-8).
	card, err := queue.Get(ctx, pending[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	if card.Card["call_graph"] == nil || card.Card["risk_breakdown"] == nil {
		t.Errorf("card incomplete: %v", card.Card)
	}

	decide := func(artifactID string, v validation.Verdict) {
		t.Helper()
		for _, item := range pending {
			if item.ArtifactID == artifactID {
				decided, err := queue.Decide(ctx, item.ID, v, "reviewer-1", "test")
				if err != nil {
					t.Fatal(err)
				}
				if err := orch.ApplyVerdict(ctx, decided, v, nil, "reviewer-1"); err != nil {
					t.Fatal(err)
				}
				return
			}
		}
		t.Fatalf("no pending review for %s", artifactID)
	}

	decide(approveMe.GetArtifactId(), validation.VerdictApprove)
	decide(rejectMe.GetArtifactId(), validation.VerdictReject)

	a, _ := store.Get(ctx, approveMe.GetArtifactId())
	if a.Status != repository.StatusApproved {
		t.Errorf("approved artifact status = %s", a.Status)
	}
	r, _ := store.Get(ctx, rejectMe.GetArtifactId())
	if r.Status != repository.StatusRejected {
		t.Errorf("rejected artifact status = %s", r.Status)
	}

	// Queue drained.
	left, _ := queue.ListPending(ctx, 10)
	if len(left) != 0 {
		t.Errorf("pending after verdicts = %d, want 0", len(left))
	}

	// Double-decide is rejected.
	if _, err := queue.Decide(ctx, pending[0].ID, validation.VerdictReject, "reviewer-2", ""); err == nil {
		t.Error("second verdict on same review accepted")
	}
}

// TestIntegrationEditVerdictRevalidates covers P2 / E06-F05: an Edit
// verdict republishes the edited content as a new candidate for the same
// artifact, which re-enters validation as a new DRAFT version.
func TestIntegrationEditVerdictRevalidates(t *testing.T) {
	orch, queue, store, pub := setupValidationWithPub(t)
	ctx := context.Background()

	c := seedCandidate(t, store, "high-edit-me", eventsv1.RiskLevel_RISK_LEVEL_HIGH, "purge_all")
	data, _ := proto.Marshal(c)
	if err := orch.HandleCandidate(ctx, data); err != nil {
		t.Fatal(err)
	}

	pending, err := queue.ListPending(ctx, 10)
	if err != nil || len(pending) != 1 {
		t.Fatalf("pending = %d (%v), want 1", len(pending), err)
	}

	before, err := store.Get(ctx, c.GetArtifactId())
	if err != nil {
		t.Fatal(err)
	}

	edited := map[string]any{"steps": []any{map[string]any{"tool": "fetch"}}}
	decided, err := queue.Decide(ctx, pending[0].ID, validation.VerdictEdit, "reviewer-1", "made it read-only")
	if err != nil {
		t.Fatal(err)
	}
	if err := orch.ApplyVerdict(ctx, decided, validation.VerdictEdit, edited, "reviewer-1"); err != nil {
		t.Fatal(err)
	}

	// The edited content was republished as a candidate for the same id.
	if len(pub.candidates) != 1 {
		t.Fatalf("republished candidates = %d, want 1", len(pub.candidates))
	}
	rc := pub.candidates[0]
	if rc.GetArtifactId() != c.GetArtifactId() {
		t.Errorf("republished artifact_id = %s, want %s", rc.GetArtifactId(), c.GetArtifactId())
	}
	if rc.GetProvenance().GetCreatedBy() != "review:reviewer-1" {
		t.Errorf("created_by = %s", rc.GetProvenance().GetCreatedBy())
	}

	// The repository ingested the edit as a new draft version.
	after, err := store.Get(ctx, c.GetArtifactId())
	if err != nil {
		t.Fatal(err)
	}
	if after.Status != repository.StatusDraft {
		t.Errorf("status after edit = %s, want draft (re-validation)", after.Status)
	}
	if after.Version == before.Version {
		t.Errorf("version unchanged (%s), want bump on edited content", after.Version)
	}
	steps, _ := after.Content["steps"].([]any)
	if len(steps) != 1 {
		t.Errorf("edited content not applied: %v", after.Content)
	}

	// An edit without edited_content is refused.
	if err := orch.ApplyVerdict(ctx, decided, validation.VerdictEdit, nil, "reviewer-1"); err == nil {
		t.Error("edit verdict without content accepted")
	}
}

// TestIntegrationValidationGRPC covers the review gRPC surface end to end:
// list pending → get card → submit verdict, plus argument validation.
func TestIntegrationValidationGRPC(t *testing.T) {
	orch, queue, store := setupValidation(t)
	ctx := context.Background()
	srv := validation.NewGRPCServer(queue, orch)

	c := seedCandidate(t, store, "grpc-high", eventsv1.RiskLevel_RISK_LEVEL_HIGH, "purge_all")
	data, _ := proto.Marshal(c)
	if err := orch.HandleCandidate(ctx, data); err != nil {
		t.Fatal(err)
	}

	list, err := srv.ListPendingReviews(ctx, &validationv1.ListPendingReviewsRequest{PageSize: 10})
	if err != nil {
		t.Fatal(err)
	}
	if len(list.GetItems()) != 1 {
		t.Fatalf("pending = %d, want 1", len(list.GetItems()))
	}
	item := list.GetItems()[0]
	if item.GetArtifactId() != c.GetArtifactId() || item.GetRiskLevel() == "" {
		t.Errorf("review item = %+v", item)
	}

	card, err := srv.GetReviewCard(ctx, &validationv1.GetReviewCardRequest{ReviewId: item.GetReviewId()})
	if err != nil {
		t.Fatal(err)
	}
	if card.GetCard().GetCallGraph() == nil || card.GetCard().GetRiskBreakdown() == nil {
		t.Errorf("card incomplete: %+v", card.GetCard())
	}
	if _, err := srv.GetReviewCard(ctx, &validationv1.GetReviewCardRequest{ReviewId: "00000000-0000-0000-0000-000000000000"}); status.Code(err) != codes.NotFound {
		t.Errorf("missing review error = %v, want NotFound", err)
	}

	// Bad arguments.
	if _, err := srv.SubmitVerdict(ctx, &validationv1.SubmitVerdictRequest{
		ReviewId: item.GetReviewId(), Verdict: validationv1.Verdict_VERDICT_APPROVE,
	}); status.Code(err) != codes.InvalidArgument {
		t.Errorf("missing reviewer error = %v, want InvalidArgument", err)
	}
	if _, err := srv.SubmitVerdict(ctx, &validationv1.SubmitVerdictRequest{
		ReviewId: item.GetReviewId(), ReviewerId: "r1",
	}); status.Code(err) != codes.InvalidArgument {
		t.Errorf("unspecified verdict error = %v, want InvalidArgument", err)
	}

	// Approve through the RPC and check the repository state.
	resp, err := srv.SubmitVerdict(ctx, &validationv1.SubmitVerdictRequest{
		ReviewId:   item.GetReviewId(),
		Verdict:    validationv1.Verdict_VERDICT_APPROVE,
		ReviewerId: "reviewer-1",
		Comment:    "ok",
	})
	if err != nil || !resp.GetAccepted() {
		t.Fatalf("submit verdict: %v accepted=%v", err, resp.GetAccepted())
	}
	a, err := store.Get(ctx, c.GetArtifactId())
	if err != nil {
		t.Fatal(err)
	}
	if a.Status != repository.StatusApproved {
		t.Errorf("status = %s, want approved", a.Status)
	}

	// Second verdict on the same review is rejected.
	if _, err := srv.SubmitVerdict(ctx, &validationv1.SubmitVerdictRequest{
		ReviewId:   item.GetReviewId(),
		Verdict:    validationv1.Verdict_VERDICT_REJECT,
		ReviewerId: "reviewer-2",
	}); err == nil {
		t.Error("double verdict accepted")
	}
}