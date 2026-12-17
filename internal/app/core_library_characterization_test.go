package app

import (
	"context"
	"fmt"
	"reflect"
	"sync"
	"testing"
	"time"

	vulpineruntime "github.com/Zts0hg/vulpine/internal/runtime"
	"github.com/Zts0hg/vulpine/internal/session"
)

type coreLibraryBaselineSession func(context.Context, vulpineruntime.RunSpec) (vulpineruntime.RunResult, error)

/* Run delegates to the controlled baseline runtime session. */
func (run coreLibraryBaselineSession) Run(ctx context.Context, spec vulpineruntime.RunSpec) (vulpineruntime.RunResult, error) {
	return run(ctx, spec)
}

/* TestCoreLibraryBaselineInteractiveRunAdmissionIncludesAfterRun freezes the
 * ordinary application's admission boundary, including its synchronous post-run
 * hook. The follow-up operations deliberately use an uncoordinated fake session
 * so runtime admission cannot hide a missing application boundary. */
func TestCoreLibraryBaselineInteractiveRunAdmissionIncludesAfterRun(t *testing.T) {
	for _, operation := range []string{"run", "new_session"} {
		t.Run(operation, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			afterEntered := make(chan struct{})
			releaseAfter := make(chan struct{})
			var releaseOnce sync.Once
			release := func() { releaseOnce.Do(func() { close(releaseAfter) }) }
			defer release()
			entered := make(chan string, 4)
			permissions := &interactivePermissionStub{state: PermissionState{SessionGrantCount: 2}}
			firstSession := coreLibraryBaselineSession(func(_ context.Context, spec vulpineruntime.RunSpec) (vulpineruntime.RunResult, error) {
				return vulpineruntime.RunResult{SessionID: "first", RunID: session.RunID(spec.Prompt)}, nil
			})
			next := InteractiveRuntimeBinding{
				Session: firstSession,
				State: func() InteractiveSessionState {
					return InteractiveSessionState{Session: SessionInfo{ID: "next"}}
				},
			}
			application, err := NewInteractiveRuntimeApplication(InteractiveRuntimeApplicationConfig{
				Initial: InteractiveRuntimeBinding{
					Session: firstSession,
					State: func() InteractiveSessionState {
						return InteractiveSessionState{Session: SessionInfo{ID: "first"}}
					},
					BeforeRun: func(_ context.Context, command RunCommand) error {
						if command.Prompt != "first" {
							entered <- "run"
						}
						return nil
					},
					AfterRun: func(runCtx context.Context, result vulpineruntime.RunResult, _ error) {
						if result.RunID == "first" {
							close(afterEntered)
							select {
							case <-releaseAfter:
							case <-runCtx.Done():
							}
						}
					},
					Close: func(context.Context) error {
						entered <- "close"
						return nil
					},
				},
				NewSession: func(context.Context) (InteractiveRuntimeBinding, error) {
					entered <- "create"
					return next, nil
				},
				Permissions: permissions,
			})
			if err != nil {
				t.Fatal(err)
			}
			firstDone := make(chan error, 1)
			go func() {
				_, runErr := application.Run(ctx, RunCommand{Prompt: "first"}, nil)
				firstDone <- runErr
			}()
			coreLibraryBaselineReceive(t, ctx, afterEntered)

			requested := make(chan struct{})
			secondDone := make(chan error, 1)
			go func() {
				close(requested)
				if operation == "run" {
					outcome, runErr := application.Run(ctx, RunCommand{Prompt: "second"}, nil)
					if runErr == nil && (outcome == nil || outcome.RunID != "second") {
						runErr = fmt.Errorf("follow-up run outcome = %#v", outcome)
					}
					secondDone <- runErr
					return
				}
				state, switchErr := application.NewSession(ctx, NewSessionCommand{})
				if switchErr == nil && state.Session.ID != "next" {
					switchErr = fmt.Errorf("replacement state = %#v", state)
				}
				secondDone <- switchErr
			}()
			coreLibraryBaselineReceive(t, ctx, requested)

			/* This bounded observation checks absence while the first hook is
			 * held, rather than inspecting the mutex implementation. All work
			 * and completion use explicit barriers and the outer test deadline. */
			observation, stopObservation := context.WithTimeout(ctx, 30*time.Millisecond)
			select {
			case event := <-entered:
				stopObservation()
				t.Fatalf("follow-up entered %q before the first AfterRun completed", event)
			case <-secondDone:
				stopObservation()
				t.Fatal("follow-up completed before the first AfterRun completed")
			case <-observation.Done():
				stopObservation()
				if ctx.Err() != nil {
					t.Fatal(ctx.Err())
				}
			}
			if permissions.cleared != 0 || application.State().Session.ID != "first" {
				t.Fatal("follow-up replaced the session or cleared grants while AfterRun was active")
			}
			release()
			if runErr := coreLibraryBaselineReceive(t, ctx, firstDone); runErr != nil {
				t.Fatal(runErr)
			}
			if followupErr := coreLibraryBaselineReceive(t, ctx, secondDone); followupErr != nil {
				t.Fatal(followupErr)
			}
			wantEvents := []string{"run"}
			if operation == "new_session" {
				wantEvents = []string{"create", "close"}
				if permissions.cleared != 1 {
					t.Fatalf("permission clears = %d, want 1 after the switch", permissions.cleared)
				}
			}
			for _, want := range wantEvents {
				if got := coreLibraryBaselineReceive(t, ctx, entered); got != want {
					t.Fatalf("follow-up event = %q, want %q", got, want)
				}
			}
		})
	}
}

/* TestCoreLibraryBaselineInteractiveFutureSelectionsStayFrozenDuringRun
 * records the existing distinction between active run inputs and future
 * process selections while the actual application Run is still suspended. */
func TestCoreLibraryBaselineInteractiveFutureSelectionsStayFrozenDuringRun(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	releaseFirst := make(chan struct{})
	var releaseOnce sync.Once
	release := func() { releaseOnce.Do(func() { close(releaseFirst) }) }
	defer release()
	specs := make(chan vulpineruntime.RunSpec, 2)
	runner := coreLibraryBaselineSession(func(runCtx context.Context, spec vulpineruntime.RunSpec) (vulpineruntime.RunResult, error) {
		specs <- spec
		if spec.Prompt == "first" {
			select {
			case <-releaseFirst:
			case <-runCtx.Done():
				return vulpineruntime.RunResult{}, runCtx.Err()
			}
		}
		return vulpineruntime.RunResult{SessionID: "session", RunID: session.RunID(spec.Prompt)}, nil
	})
	application, err := NewInteractiveRuntimeApplication(InteractiveRuntimeApplicationConfig{
		Initial: InteractiveRuntimeBinding{
			Session: runner,
			State: func() InteractiveSessionState {
				return InteractiveSessionState{Session: SessionInfo{ID: "session"}}
			},
		},
		RunSpec: vulpineruntime.RunSpec{ProviderProtocol: "openai", AllowedTools: []string{"read_file"}},
		Model:   "model-a", Effort: "low", CollaborationMode: "default",
		NormalizeCollaboration: func(mode string) string { return "resolved:" + mode },
		Permissions:            &interactivePermissionStub{},
	})
	if err != nil {
		t.Fatal(err)
	}
	firstDone := make(chan error, 1)
	go func() {
		_, runErr := application.Run(ctx, RunCommand{Prompt: "first"}, nil)
		firstDone <- runErr
	}()
	first := coreLibraryBaselineReceive(t, ctx, specs)
	if _, err := application.UpdateModel(ctx, ModelCommand{Model: "model-b"}); err != nil {
		t.Fatal(err)
	}
	application.UpdateEffort(ctx, EffortCommand{Effort: "high"})
	application.UpdateCollaborationMode(ctx, CollaborationCommand{Mode: "formal_plan"})
	state := application.State()
	if state.Model != "model-b" || state.Effort != "high" || state.CollaborationMode != "resolved:formal_plan" {
		t.Fatalf("future selections = %#v", state)
	}
	if first.Model != "model-a" || first.Effort != "low" || first.CollaborationMode != "resolved:default" ||
		first.SessionID != "session" || !reflect.DeepEqual(first.AllowedTools, []string{"read_file"}) {
		t.Fatalf("in-flight specification = %#v", first)
	}
	release()
	if runErr := coreLibraryBaselineReceive(t, ctx, firstDone); runErr != nil {
		t.Fatal(runErr)
	}
	if _, err := application.Run(ctx, RunCommand{Prompt: "second"}, nil); err != nil {
		t.Fatal(err)
	}
	second := coreLibraryBaselineReceive(t, ctx, specs)
	if second.Model != "model-b" || second.Effort != "high" || second.CollaborationMode != "resolved:formal_plan" ||
		second.SessionID != first.SessionID || !reflect.DeepEqual(second.AllowedTools, first.AllowedTools) {
		t.Fatalf("next specification = %#v", second)
	}
}

func coreLibraryBaselineReceive[T any](t *testing.T, ctx context.Context, values <-chan T) T {
	t.Helper()
	select {
	case value := <-values:
		return value
	case <-ctx.Done():
		t.Fatal(ctx.Err())
		var zero T
		return zero
	}
}
