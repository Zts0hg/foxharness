package app

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/Zts0hg/vulpine/internal/engine"
	vulpineruntime "github.com/Zts0hg/vulpine/internal/runtime"
	"github.com/Zts0hg/vulpine/internal/schema"
)

/* TestCompleteStagePreservesCanonicalFailureAndFrozenRunHooks verifies the unfiltered scenario stage body. */
func TestCompleteStagePreservesCanonicalFailureAndFrozenRunHooks(t *testing.T) {
	cause := errors.New("model failed after evidence")
	permission := &stagePermission{}
	order := []string{}
	var actual vulpineruntime.RunSpec
	canonical := vulpineruntime.RunResult{SessionID: "session", RunID: "run", CommittedMessage: "committed", Outcome: engine.RunOutcome{FinalMessage: "retained partial", FinishReason: "provider_error", TurnCount: 2, Usage: schema.Usage{InputTokens: 9, OutputTokens: 4, CacheReadTokens: 6}, ErrorKind: "provider", Err: cause}, ArtifactPaths: []string{"/artifact"}, Warnings: []vulpineruntime.RunWarning{{Sink: "trace", Operation: "write", Error: "observational"}}}
	baseTools := []string{"read_file"}
	application, err := NewRuntimeApplication(RuntimeApplicationConfig{Info: SessionInfo{ID: "session", Directory: "/session"}, RunSpec: vulpineruntime.RunSpec{Model: "frozen", Effort: "high", AllowedTools: baseTools, Permission: permission}, Session: coreLibraryBaselineSession(func(_ context.Context, spec vulpineruntime.RunSpec) (vulpineruntime.RunResult, error) {
		order = append(order, "runtime")
		actual = spec
		return canonical, cause
	}), BeforeRun: func(context.Context, RunCommand) error { order = append(order, "before"); return nil }, AfterRun: func(_ context.Context, result vulpineruntime.RunResult, err error) {
		order = append(order, "after")
		if result.RunID != "run" || !errors.Is(err, cause) {
			t.Error("after hook lost canonical failure")
		}
	}})
	if err != nil {
		t.Fatal(err)
	}
	baseTools[0] = "write_file"
	turns, timeout := 3, time.Minute
	outcome, err := application.RunComplete(context.Background(), RunCommand{Prompt: "prepared", DisplayPrompt: "display", AllowedTools: []string{}, MaxTurns: &turns, Timeout: &timeout}, nil)
	if !errors.Is(err, cause) || outcome.SessionID != "session" || outcome.RunID != "run" || outcome.FinalMessage != "retained partial" || outcome.CommittedMessage != "committed" || outcome.FinishReason != "provider_error" || outcome.Usage.CacheReadTokens != 6 || len(outcome.ArtifactPaths) != 1 || len(outcome.Warnings) != 1 || outcome.Error != cause.Error() || outcome.MetricsPath != "/session/runs/run/metrics.jsonl" {
		t.Fatalf("full outcome=%#v/%v", outcome, err)
	}
	if !reflect.DeepEqual(order, []string{"before", "runtime", "after"}) || actual.Prompt != "prepared" || actual.DisplayPrompt != "display" || actual.Model != "frozen" || actual.Effort != "high" || actual.Permission != permission || actual.AllowedTools == nil || len(actual.AllowedTools) != 0 || *actual.MaxTurns != 3 || *actual.TaskTimeout != time.Minute {
		t.Fatalf("execution order=%v spec=%#v", order, actual)
	}
	outcome.ArtifactPaths[0] = "changed"
	outcome.Warnings[0].Error = "changed"
	if canonical.ArtifactPaths[0] != "/artifact" || canonical.Warnings[0].Error != "observational" {
		t.Fatal("application result mutated canonical evidence")
	}
	order = nil
	legacy, err := application.Run(context.Background(), RunCommand{Prompt: "ordinary"}, nil)
	if legacy != nil || !errors.Is(err, cause) || !reflect.DeepEqual(order, []string{"before", "runtime", "after"}) {
		t.Fatalf("ordinary projection changed: %#v/%v/%v", legacy, err, order)
	}
}

/* stagePermission is an inert frozen permission identity for stage assembly assertions. */
type stagePermission struct{}

/* ChildScope preserves the inert permission identity in the controlled runtime fixture. */
func (p *stagePermission) ChildScope(context.Context, vulpineruntime.ChildPermissionRequest) (vulpineruntime.PermissionScope, error) {
	return p, nil
}

/* TestCompleteStageStopsAtBeforeRunFailure prevents runtime and after-hook effects after rejection. */
func TestCompleteStageStopsAtBeforeRunFailure(t *testing.T) {
	cause := errors.New("preparation refused")
	application, err := NewRuntimeApplication(RuntimeApplicationConfig{Info: SessionInfo{ID: "known"}, Session: coreLibraryBaselineSession(func(context.Context, vulpineruntime.RunSpec) (vulpineruntime.RunResult, error) {
		t.Fatal("rejected stage reached runtime")
		return vulpineruntime.RunResult{}, nil
	}), BeforeRun: func(context.Context, RunCommand) error { return cause }, AfterRun: func(context.Context, vulpineruntime.RunResult, error) { t.Fatal("rejected stage ran after hook") }})
	if err != nil {
		t.Fatal(err)
	}
	result, err := application.RunComplete(context.Background(), RunCommand{Prompt: "refused"}, nil)
	if !errors.Is(err, cause) || result.SessionID != "known" || result.RunID != "" || result.MetricsPath != "" {
		t.Fatalf("preparation=%#v/%v", result, err)
	}
}
