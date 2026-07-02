package gateway

import (
	"context"
	"errors"
	"fmt"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	eventsv1 "github.com/aes-platform/aes/gen/events/v1"
	repositoryv1 "github.com/aes-platform/aes/gen/repository/v1"
)

// ArtifactExecutor is the phase-1 Execution Runtime (TRS §4.6): it resolves
// tools/call names against the repository and interprets Skill/Routine
// content (a sequence of tool steps) by delegating each step to the
// primitive executor. Unknown names fall through to the delegate, so
// builtins keep working.
type ArtifactExecutor struct {
	repo     repositoryv1.RepositoryServiceClient
	delegate Executor
}

// NewArtifactExecutor wires the interpreter around a primitive executor.
func NewArtifactExecutor(repo repositoryv1.RepositoryServiceClient, delegate Executor) *ArtifactExecutor {
	return &ArtifactExecutor{repo: repo, delegate: delegate}
}

// executableStatuses are the lifecycle states agents may invoke (§5.1):
// EXPERIMENTAL runs under canary observation, VERIFIED/APPROVED are stable.
var executableStatuses = map[eventsv1.ArtifactStatus]bool{
	eventsv1.ArtifactStatus_ARTIFACT_STATUS_EXPERIMENTAL: true,
	eventsv1.ArtifactStatus_ARTIFACT_STATUS_VERIFIED:     true,
	eventsv1.ArtifactStatus_ARTIFACT_STATUS_APPROVED:     true,
}

// Execute implements Executor.
func (e *ArtifactExecutor) Execute(ctx context.Context, session Session, name string, args map[string]any) (map[string]any, error) {
	// Builtins and directly registered tools win: they are the primitives
	// artifact steps are made of.
	result, err := e.delegate.Execute(ctx, session, name, args)
	if !errors.Is(err, ErrToolNotFound) {
		return result, err
	}

	artifact, lookupErr := e.lookup(ctx, name)
	if lookupErr != nil {
		return nil, lookupErr
	}
	return e.interpret(ctx, session, artifact, args)
}

func (e *ArtifactExecutor) lookup(ctx context.Context, name string) (*repositoryv1.Artifact, error) {
	resp, err := e.repo.ListArtifacts(ctx, &repositoryv1.ListArtifactsRequest{Name: name, PageSize: 1})
	if err != nil {
		if status.Code(err) == codes.NotFound {
			return nil, fmt.Errorf("%w: %s", ErrToolNotFound, name)
		}
		return nil, fmt.Errorf("artifact lookup: %w", err)
	}
	arts := resp.GetArtifacts()
	if len(arts) == 0 {
		return nil, fmt.Errorf("%w: %s", ErrToolNotFound, name)
	}
	a := arts[0]
	if !executableStatuses[a.GetStatus()] {
		return nil, fmt.Errorf("artifact %s is %s and cannot be executed", name, a.GetStatus())
	}
	return a, nil
}

// interpret runs Skill/Routine steps sequentially. Each step merges its
// mined constants with the caller args (constants win: they are what makes
// the pattern reproducible) plus outputs of prior steps under "_prev".
func (e *ArtifactExecutor) interpret(ctx context.Context, session Session, a *repositoryv1.Artifact, args map[string]any) (map[string]any, error) {
	switch a.GetType() {
	case eventsv1.ArtifactType_ARTIFACT_TYPE_SKILL, eventsv1.ArtifactType_ARTIFACT_TYPE_ROUTINE:
	default:
		return nil, fmt.Errorf("artifact %s type %s is not executable by the interpreter", a.GetName(), a.GetType())
	}

	content := a.GetContent().AsMap()
	rawSteps, _ := content["steps"].([]any)
	if len(rawSteps) == 0 {
		return nil, fmt.Errorf("artifact %s has no steps", a.GetName())
	}

	var outputs []any
	var prev map[string]any
	for i, raw := range rawSteps {
		step, ok := raw.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("artifact %s step %d is malformed", a.GetName(), i)
		}
		tool, _ := step["tool"].(string)
		if tool == "" {
			return nil, fmt.Errorf("artifact %s step %d has no tool", a.GetName(), i)
		}

		stepArgs := map[string]any{}
		for k, v := range args {
			stepArgs[k] = v
		}
		if constants, ok := step["constants"].(map[string]any); ok {
			for k, v := range constants {
				stepArgs[k] = v
			}
		}
		if prev != nil {
			stepArgs["_prev"] = prev
		}

		out, err := e.delegate.Execute(ctx, session, tool, stepArgs)
		if err != nil {
			return nil, fmt.Errorf("artifact %s step %d (%s): %w", a.GetName(), i, tool, err)
		}
		outputs = append(outputs, out)
		prev = out
	}

	return map[string]any{
		"artifact": a.GetName(),
		"version":  a.GetVersion(),
		"steps":    outputs,
		"result":   prev,
	}, nil
}
