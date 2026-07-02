package validation

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"

	eventsv1 "github.com/aes-platform/aes/gen/events/v1"
)

// Step is one tool invocation in a test case.
type Step struct {
	Tool string
	Args map[string]any
}

// TestCase replays an artifact's step sequence (E06-F03-T01).
type TestCase struct {
	Steps []Step
}

// CaseResult is the outcome of one test case run.
type CaseResult struct {
	Passed      bool
	FailedStep  int
	Reason      string
	SideEffects bool
}

// Runner executes a test case in isolation. LocalRunner runs in-process
// against mocks; a K8s Job runner slots in for production (ADR-009) behind
// the same interface.
type Runner interface {
	RunCase(ctx context.Context, tc TestCase) (CaseResult, error)
}

// GenerateTestCases derives test cases from candidate content: the step
// sequence with constants baked in (E06-F03-T01).
func GenerateTestCases(c *eventsv1.ArtifactCandidate) []TestCase {
	content := c.GetContent().AsMap()
	rawSteps, _ := content["steps"].([]any)
	if len(rawSteps) == 0 {
		return nil
	}
	steps := make([]Step, 0, len(rawSteps))
	for _, rs := range rawSteps {
		m, ok := rs.(map[string]any)
		if !ok {
			continue
		}
		step := Step{Args: map[string]any{}}
		step.Tool, _ = m["tool"].(string)
		if consts, ok := m["constants"].(map[string]any); ok {
			for k, v := range consts {
				step.Args[k] = v
			}
		}
		steps = append(steps, step)
	}
	return []TestCase{{Steps: steps}}
}

// Sandbox validates a candidate by executing its test cases (E06-F03-T03).
type Sandbox struct {
	runner Runner
	log    *slog.Logger
}

// NewSandbox wires the executor; log may be nil.
func NewSandbox(runner Runner, log *slog.Logger) *Sandbox {
	if log == nil {
		log = slog.Default()
	}
	return &Sandbox{runner: runner, log: log}
}

// Validate runs all cases: every case must pass without side effects for
// VERIFIED; any failure yields REJECTED. Infrastructure errors propagate
// so orchestration can retry instead of mis-rejecting.
func (s *Sandbox) Validate(ctx context.Context, c *eventsv1.ArtifactCandidate) (eventsv1.ArtifactStatus, error) {
	cases := GenerateTestCases(c)
	if len(cases) == 0 {
		return eventsv1.ArtifactStatus_ARTIFACT_STATUS_REJECTED, nil
	}
	for i, tc := range cases {
		res, err := s.runner.RunCase(ctx, tc)
		if err != nil {
			return eventsv1.ArtifactStatus_ARTIFACT_STATUS_UNSPECIFIED,
				fmt.Errorf("sandbox case %d: %w", i, err)
		}
		if !res.Passed {
			s.log.InfoContext(ctx, "sandbox case failed",
				"artifact", c.GetArtifactId(), "case", i, "step", res.FailedStep, "reason", res.Reason)
			return eventsv1.ArtifactStatus_ARTIFACT_STATUS_REJECTED, nil
		}
		if res.SideEffects {
			s.log.InfoContext(ctx, "sandbox detected side effects", "artifact", c.GetArtifactId())
			return eventsv1.ArtifactStatus_ARTIFACT_STATUS_REJECTED, nil
		}
	}
	return eventsv1.ArtifactStatus_ARTIFACT_STATUS_VERIFIED, nil
}

// ErrUnknownTool is returned by MockTools for unconfigured tools.
var ErrUnknownTool = errors.New("unknown tool")

// MockTools is the mock dependency server for sandbox runs (E06-F03-T04):
// configurable responses, records every call.
type MockTools struct {
	mu        sync.Mutex
	responses map[string]map[string]any
	calls     map[string][]map[string]any
}

// NewMockTools creates an empty registry.
func NewMockTools() *MockTools {
	return &MockTools{
		responses: map[string]map[string]any{},
		calls:     map[string][]map[string]any{},
	}
}

// Respond configures the canned response for a tool.
func (m *MockTools) Respond(tool string, response map[string]any) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.responses[tool] = response
}

// Call executes a mocked tool and records the invocation.
func (m *MockTools) Call(_ context.Context, tool string, args map[string]any) (map[string]any, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.calls[tool] = append(m.calls[tool], args)
	resp, ok := m.responses[tool]
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrUnknownTool, tool)
	}
	return resp, nil
}

// Calls returns recorded invocations for side-effect inspection.
func (m *MockTools) Calls(tool string) []map[string]any {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.calls[tool]
}

// LocalRunner executes cases in-process against MockTools.
type LocalRunner struct {
	mocks *MockTools
	log   *slog.Logger
}

// NewLocalRunner wires the runner; log may be nil.
func NewLocalRunner(mocks *MockTools, log *slog.Logger) *LocalRunner {
	if log == nil {
		log = slog.Default()
	}
	return &LocalRunner{mocks: mocks, log: log}
}

// RunCase implements Runner. A step hitting an unmocked tool fails the
// case rather than erroring: the artifact references unknown dependencies.
func (r *LocalRunner) RunCase(ctx context.Context, tc TestCase) (CaseResult, error) {
	for i, step := range tc.Steps {
		if _, err := r.mocks.Call(ctx, step.Tool, step.Args); err != nil {
			if errors.Is(err, ErrUnknownTool) {
				return CaseResult{Passed: false, FailedStep: i, Reason: err.Error()}, nil
			}
			return CaseResult{}, err
		}
	}
	return CaseResult{Passed: true}, nil
}
