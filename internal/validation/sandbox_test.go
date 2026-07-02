package validation

import (
	"context"
	"errors"
	"testing"

	"google.golang.org/protobuf/types/known/structpb"

	eventsv1 "github.com/aes-platform/aes/gen/events/v1"
)

func candidateFixture(t *testing.T) *eventsv1.ArtifactCandidate {
	t.Helper()
	content, err := structpb.NewStruct(map[string]any{
		"steps": []any{
			map[string]any{"tool": "fetch", "constants": map[string]any{"method": "GET"}},
			map[string]any{"tool": "parse"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	return &eventsv1.ArtifactCandidate{
		ArtifactId: "art-1",
		Name:       "fetch-then-parse",
		Content:    content,
	}
}

func TestGenerateTestCases(t *testing.T) {
	cases := GenerateTestCases(candidateFixture(t))
	if len(cases) == 0 {
		t.Fatal("no test cases generated")
	}
	if len(cases[0].Steps) != 2 {
		t.Errorf("steps = %d, want 2", len(cases[0].Steps))
	}
	if cases[0].Steps[0].Tool != "fetch" {
		t.Errorf("first step tool = %s", cases[0].Steps[0].Tool)
	}
	if cases[0].Steps[0].Args["method"] != "GET" {
		t.Error("constants not baked into test case args")
	}
}

// scriptedRunner returns pre-programmed step results.
type scriptedRunner struct {
	fail      bool
	sideEffct bool
}

func (s *scriptedRunner) RunCase(_ context.Context, tc TestCase) (CaseResult, error) {
	if s.fail {
		return CaseResult{Passed: false, FailedStep: 1, Reason: "step failed"}, nil
	}
	return CaseResult{Passed: true, SideEffects: s.sideEffct}, nil
}

func TestEvaluatePass(t *testing.T) {
	sb := NewSandbox(&scriptedRunner{}, nil)
	verdict, err := sb.Validate(context.Background(), candidateFixture(t))
	if err != nil {
		t.Fatal(err)
	}
	if verdict != eventsv1.ArtifactStatus_ARTIFACT_STATUS_VERIFIED {
		t.Errorf("verdict = %v, want VERIFIED", verdict)
	}
}

func TestEvaluateFail(t *testing.T) {
	sb := NewSandbox(&scriptedRunner{fail: true}, nil)
	verdict, err := sb.Validate(context.Background(), candidateFixture(t))
	if err != nil {
		t.Fatal(err)
	}
	if verdict != eventsv1.ArtifactStatus_ARTIFACT_STATUS_REJECTED {
		t.Errorf("verdict = %v, want REJECTED", verdict)
	}
}

func TestEvaluateSideEffectsReject(t *testing.T) {
	sb := NewSandbox(&scriptedRunner{sideEffct: true}, nil)
	verdict, err := sb.Validate(context.Background(), candidateFixture(t))
	if err != nil {
		t.Fatal(err)
	}
	if verdict != eventsv1.ArtifactStatus_ARTIFACT_STATUS_REJECTED {
		t.Errorf("verdict = %v, want REJECTED on side effects", verdict)
	}
}

type erroringRunner struct{}

func (erroringRunner) RunCase(context.Context, TestCase) (CaseResult, error) {
	return CaseResult{}, errors.New("infra failure")
}

func TestRunnerErrorPropagates(t *testing.T) {
	sb := NewSandbox(erroringRunner{}, nil)
	if _, err := sb.Validate(context.Background(), candidateFixture(t)); err == nil {
		t.Error("infra failure swallowed; must not map to REJECTED")
	}
}

func TestMockToolServer(t *testing.T) {
	m := NewMockTools()
	m.Respond("fetch", map[string]any{"body": "hello"})

	res, err := m.Call(context.Background(), "fetch", map[string]any{"url": "https://x"})
	if err != nil {
		t.Fatal(err)
	}
	if res["body"] != "hello" {
		t.Errorf("res = %v", res)
	}

	calls := m.Calls("fetch")
	if len(calls) != 1 || calls[0]["url"] != "https://x" {
		t.Errorf("recorded calls = %v", calls)
	}

	if _, err := m.Call(context.Background(), "unknown", nil); err == nil {
		t.Error("unknown tool did not error")
	}
}

func TestLocalRunnerWithMocks(t *testing.T) {
	m := NewMockTools()
	m.Respond("fetch", map[string]any{"body": "data"})
	m.Respond("parse", map[string]any{"parsed": true})

	runner := NewLocalRunner(m, nil)
	tc := TestCase{Steps: []Step{
		{Tool: "fetch", Args: map[string]any{"url": "https://x"}},
		{Tool: "parse", Args: map[string]any{}},
	}}
	res, err := runner.RunCase(context.Background(), tc)
	if err != nil {
		t.Fatal(err)
	}
	if !res.Passed {
		t.Errorf("run failed: %+v", res)
	}

	// A step calling an unmocked tool fails the case (not an infra error).
	bad := TestCase{Steps: []Step{{Tool: "missing"}}}
	res, err = runner.RunCase(context.Background(), bad)
	if err != nil {
		t.Fatal(err)
	}
	if res.Passed {
		t.Error("case with unknown tool passed")
	}
}
