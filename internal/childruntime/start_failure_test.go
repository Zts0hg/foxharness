package childruntime

import (
	"context"
	"errors"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/Zts0hg/vulpine/internal/packageconfig"
	"github.com/Zts0hg/vulpine/internal/packageloader"
	vulpineruntime "github.com/Zts0hg/vulpine/internal/runtime"
	"github.com/Zts0hg/vulpine/internal/session"
	"github.com/Zts0hg/vulpine/internal/subagent"
)

/* trackedChildBorrow controls cancellation precisely after the real owner acquires a child reference. */
type trackedChildBorrow struct {
	/* SessionServices retains the parent capability owner. */
	vulpineruntime.SessionServices
	cancel   context.CancelFunc
	borrowed vulpineruntime.SessionServices
	closes   atomic.Int32
}

/* Borrow acquires the real reference before triggering the optional cancellation. */
func (s *trackedChildBorrow) Borrow() vulpineruntime.SessionServices {
	s.borrowed = s.SessionServices.(interface {
		Borrow() vulpineruntime.SessionServices
	}).Borrow()
	if s.cancel != nil {
		s.cancel()
	}
	return &trackedBorrowedServices{SessionServices: s.borrowed, closes: &s.closes}
}

/* trackedBorrowedServices verifies exactly one lifecycle release with a live cleanup context. */
type trackedBorrowedServices struct {
	/* SessionServices owns the actual child reference. */
	vulpineruntime.SessionServices
	closes *atomic.Int32
}

/* Close records the release and rejects cleanup that reuses an expired operation context. */
func (s *trackedBorrowedServices) Close(ctx context.Context) error {
	s.closes.Add(1)
	if err := ctx.Err(); err != nil {
		return err
	}
	return s.SessionServices.Close(ctx)
}

/* TestChildStartFailureReleasesBorrowedServices covers cancellation and initializer failure or panic before ownership transfer. */
func TestChildStartFailureReleasesBorrowedServices(t *testing.T) {
	for _, mode := range []string{"cancelled", "cancel during borrow", "initialize error", "initialize panic"} {
		t.Run(mode, func(t *testing.T) {
			home, work := t.TempDir(), t.TempDir()
			stores, err := packageconfig.OpenStores(home, work)
			if err != nil {
				t.Fatal(err)
			}
			defer stores.Close()
			owner, err := packageloader.Load(context.Background(), stores, packageloader.Config{})
			if err != nil {
				t.Fatal(err)
			}
			services, err := owner.NewServices(nil, nil)
			if err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			tracked := &trackedChildBorrow{SessionServices: services}
			defer func() {
				if tracked.borrowed != nil {
					_ = tracked.borrowed.Close(context.Background())
				}
				_ = services.Close(context.Background())
				_ = owner.Close()
			}()
			if mode == "cancelled" {
				cancel()
			}
			if mode == "cancel during borrow" {
				tracked.cancel = cancel
			}
			var runErr error
			if strings.HasPrefix(mode, "initialize") {
				h, err := vulpineruntime.NewRuntimeHarness(session.NewFileStoreWithHome(work, home), vulpineruntime.HarnessDependencies{
					InitializeSession: func(context.Context, vulpineruntime.AgentSessionSnapshot) error {
						if mode == "initialize panic" {
							panic("fixture initialization")
						}
						return errors.New("fixture initialization")
					},
				})
				if err != nil {
					t.Fatal(err)
				}
				runner, err := h.NewChildRunnerFromFrozenParent(vulpineruntime.FrozenParentRun{Profile: vulpineruntime.CLIExec, SessionID: "parent", RunID: "parent-run", WorkDir: work, AllowedTools: []string{}, Services: tracked, Context: ctx})
				if err != nil {
					t.Fatal(err)
				}
				_, runErr = runner.Run(ctx, vulpineruntime.ChildRunRequest{InvocationID: "child-invocation", Task: "inspect", Depth: 1})
			} else {
				runner := New(Config{Provider: &captureProvider{}, HomeDir: home, WorkDir: work, ParentProfile: CLIExec, Services: tracked, ParentTools: []string{}})
				_, runErr = runner.Run(ctx, subagent.Request{ParentSessionID: "parent", ParentRunID: "parent-run", Task: "inspect", Depth: 1})
			}
			if runErr == nil {
				t.Fatalf("run error=%v", runErr)
			}
			if strings.HasPrefix(mode, "cancel") && !errors.Is(runErr, context.Canceled) {
				t.Fatalf("lost cancellation: %v", runErr)
			}
			if strings.HasPrefix(mode, "initialize") && !strings.Contains(runErr.Error(), "fixture initialization") {
				t.Fatalf("lost initialization error: %v", runErr)
			}
			if n := tracked.closes.Load(); n != 1 {
				t.Errorf("borrowed close count=%d, want 1", n)
			}
			if err := services.Close(context.Background()); err != nil {
				t.Errorf("parent close: %v", err)
			}
			if err := owner.Close(); err != nil {
				t.Errorf("owner close: %v", err)
			}
		})
	}
}
