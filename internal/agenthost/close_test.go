package agenthost

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Zts0hg/vulpine/agent"
	"github.com/Zts0hg/vulpine/internal/packageconfig"
	"github.com/Zts0hg/vulpine/internal/packageinstall"
	vulpineruntime "github.com/Zts0hg/vulpine/internal/runtime"
	"github.com/Zts0hg/vulpine/internal/session"
)

/* TestPublicCloseCancelsBeforeBusyAndRejectsAdmissions exercises close from an active callback. */
func TestPublicCloseCancelsBeforeBusyAndRejectsAdmissions(t *testing.T) {
	for _, target := range []string{"session", "host"} {
		t.Run(target, func(t *testing.T) {
			requests := make(chan modelObservation, 8)
			h, err := newHost(context.Background(), embeddedConfig(t, modelEndpoint(t, target, requests).URL))
			if err != nil {
				t.Fatal(err)
			}
			defer h.Close(context.Background())
			s, err := h.CreateSession(context.Background(), agent.SessionOptions{})
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close(context.Background())
			called := false
			result, runErr := s.Run(context.Background(), agent.RunRequest{Prompt: "cancel from callback"}, agent.ObserverFunc(func(ctx context.Context, event agent.Event) {
				if event.Kind != agent.EventRunStarted {
					return
				}
				called = true
				var closeErr error
				if target == "host" {
					closeErr = h.Close(ctx)
				} else {
					closeErr = s.Close(ctx)
				}
				var failure *agent.Failure
				if !errors.As(closeErr, &failure) || failure.Code != agent.CodeSessionBusy || !failure.Retryable {
					t.Errorf("callback close=%v", closeErr)
				}
				if ctx.Err() == nil {
					t.Error("close returned busy without cancelling the active operation")
				}
				_, rejected := s.Run(context.Background(), agent.RunRequest{Prompt: "must not start"}, nil)
				if !errors.As(rejected, &failure) || failure.Code != agent.CodeSessionClosed {
					t.Errorf("admission after close=%v", rejected)
				}
				if err := h.composition.packages.Close(); err == nil {
					t.Error("busy session released shared package references")
				}
			}))
			requireFailure(t, runErr, agent.CodeCancelled)
			if !called || result.Status != agent.StatusCancelled || result.RunID == "" {
				t.Fatalf("cancelled=%#v", result)
			}
			cancelled, cancel := context.WithCancel(context.Background())
			cancel()
			if err := s.Close(cancelled); err != nil {
				t.Fatal(err)
			}
			if err := s.Close(cancelled); err != nil {
				t.Fatal(err)
			}
			if err := h.Close(cancelled); err != nil {
				t.Fatal(err)
			}
			if err := h.Close(cancelled); err != nil {
				t.Fatal(err)
			}
			if _, err := h.CreateSession(context.Background(), agent.SessionOptions{}); err == nil {
				t.Fatal("closed host admitted a session")
			}
			if len(requests) != 0 {
				t.Fatal("terminal cleanup started model work")
			}
		})
	}
}

/* finishFaultStore preserves the production store except for controlled terminal-write failures. */
type finishFaultStore struct {
	*session.FileStore
	fail     atomic.Bool
	attempts atomic.Int32
}

/* FinishRun exposes recovery without replacing core live-state ownership. */
func (s *finishFaultStore) FinishRun(run *session.StoredRun) error {
	s.attempts.Add(1)
	if s.fail.Load() {
		return errors.New("injected finish persistence failure")
	}
	return s.FileStore.FinishRun(run)
}

/* TestPublicCloseRetainsRecoveryAndGenerationUntilRetry uses actual persisted state and package leases. */
func TestPublicCloseRetainsRecoveryAndGenerationUntilRetry(t *testing.T) {
	requests := make(chan modelObservation, 8)
	config := embeddedConfig(t, modelEndpoint(t, "recover", requests).URL)
	installSkillFixture(t, config, "---\ndescription: retained fixture\n---\nfixture")
	h, err := newHost(context.Background(), config)
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close(context.Background())
	store := &finishFaultStore{FileStore: h.composition.store}
	store.fail.Store(true)
	h.composition.harness, err = vulpineruntime.NewRuntimeHarness(store, h.composition.dependencies())
	if err != nil {
		t.Fatal(err)
	}
	s, err := h.CreateSession(context.Background(), agent.SessionOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close(context.Background())
	result, err := s.Run(context.Background(), agent.RunRequest{Prompt: "one authoritative run"}, nil)
	if err != nil || result.Status != agent.StatusSucceeded || result.RunID == "" {
		t.Fatalf("run=%#v/%v", result, err)
	}
	if store.attempts.Load() != 1 {
		t.Fatalf("finish attempts=%d", store.attempts.Load())
	}
	_, err = s.Run(context.Background(), agent.RunRequest{Prompt: "blocked by recovery"}, nil)
	requireFailure(t, err, agent.CodeRecoveryRequired)
	stores, err := packageconfig.OpenStores(config.UserHome, config.WorkDir)
	if err != nil {
		t.Fatal(err)
	}
	defer stores.Close()
	manager := packageinstall.Manager{Stores: stores}
	removed, err := manager.Remove(context.Background(), agent.ScopeProject, "guide")
	if err != nil || !removed.Removed || !removed.CleanupPending {
		t.Fatalf("remove=%#v/%v", removed, err)
	}
	for _, close := range []func(context.Context) error{s.Close, h.Close} {
		failure := requireFailure(t, close(context.Background()), agent.CodeRecoveryRequired)
		if !failure.Retryable {
			t.Fatal("recovery failure was not retryable")
		}
		if _, err := h.composition.harness.OpenSession(context.Background(), vulpineruntime.Embedded, session.ID(s.Info().ID)); !errors.Is(err, vulpineruntime.ErrSessionAlreadyOpen) {
			t.Fatalf("live recovery lease=%v", err)
		}
		if err := h.composition.packages.Close(); err == nil {
			t.Fatal("recovery released session package reference")
		}
		if busy, err := manager.Cleanup(context.Background(), agent.ScopeProject, removed.Record); err != nil || !busy {
			t.Fatalf("retained generation=%v/%v", busy, err)
		}
	}
	store.fail.Store(false)
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	if err := h.Close(cancelled); err != nil {
		t.Fatal(err)
	}
	if store.attempts.Load() != 4 {
		t.Fatalf("recovery attempts=%d", store.attempts.Load())
	}
	if err := h.Close(cancelled); err != nil {
		t.Fatal(err)
	}
	if store.attempts.Load() != 4 || len(requests) != 1 {
		t.Fatal("successful retry repeated terminal persistence or model execution")
	}
	if busy, err := manager.Cleanup(context.Background(), agent.ScopeProject, removed.Record); err != nil || busy {
		t.Fatalf("released generation=%v/%v", busy, err)
	}
}

/* closeContextServices observes terminal cleanup independently of model and package behavior. */
type closeContextServices struct {
	closes    int
	err       error
	remaining time.Duration
}

/* Capabilities supplies no executable external tools. */
func (*closeContextServices) Capabilities() []vulpineruntime.ExternalCapability { return nil }

/* Reconnect is unused by the cleanup-only fixture. */
func (*closeContextServices) Reconnect(context.Context, string) error { return nil }

/* Close captures the supplied terminal lifetime exactly once. */
func (s *closeContextServices) Close(ctx context.Context) error {
	s.closes++
	s.err = ctx.Err()
	if deadline, ok := ctx.Deadline(); ok {
		s.remaining = time.Until(deadline)
	}
	return nil
}

/* TestPublicIdleCloseUsesFreshBoundedContext verifies cleanup after an already cancelled caller. */
func TestPublicIdleCloseUsesFreshBoundedContext(t *testing.T) {
	h, err := newHost(context.Background(), embeddedConfig(t, "http://127.0.0.1:1"))
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close(context.Background())
	services := &closeContextServices{}
	h.composition.harness, err = vulpineruntime.NewRuntimeHarness(h.composition.store, vulpineruntime.HarnessDependencies{NewSessionServices: func(context.Context, vulpineruntime.AgentSessionSnapshot) (vulpineruntime.SessionServices, error) {
		return services, nil
	}})
	if err != nil {
		t.Fatal(err)
	}
	s, err := h.CreateSession(context.Background(), agent.SessionOptions{})
	if err != nil {
		t.Fatal(err)
	}
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	for range 2 {
		if err := s.Close(cancelled); err != nil {
			t.Fatal(err)
		}
	}
	if services.closes != 1 || services.err != nil || services.remaining <= 0 || services.remaining > 5*time.Second {
		t.Fatalf("cleanup=%#v", services)
	}
}

/* TestPublicHostCloseStopsSessionAdmissionEvenWhenCleanupIsBusy fixes the host-wide admission boundary. */
func TestPublicHostCloseStopsSessionAdmissionEvenWhenCleanupIsBusy(t *testing.T) {
	requests := make(chan modelObservation, 8)
	h, err := newHost(context.Background(), embeddedConfig(t, modelEndpoint(t, "must not run", requests).URL))
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close(context.Background())
	s, err := h.CreateSession(context.Background(), agent.SessionOptions{})
	if err != nil {
		t.Fatal(err)
	}
	h.closeMu.Lock()
	closeErr := h.Close(context.Background())
	h.closeMu.Unlock()
	requireFailure(t, closeErr, agent.CodeSessionBusy)
	_, err = s.Run(context.Background(), agent.RunRequest{Prompt: "must not start during host cleanup"}, nil)
	requireFailure(t, err, agent.CodeSessionClosed)
	_, err = s.InvokeScenario(context.Background(), agent.ScenarioRequest{EntryID: "missing"}, nil)
	requireFailure(t, err, agent.CodeSessionClosed)
	if len(requests) != 0 {
		t.Fatal("closing host allowed new model effects")
	}
	if err := h.Close(context.Background()); err != nil {
		t.Fatal(err)
	}
}

/* delayedCloseServices makes service cleanup overlap a public reopen deterministically. */
type delayedCloseServices struct {
	vulpineruntime.SessionServices
	entered  chan struct{}
	release  chan struct{}
	closeErr error
}

/* Close delays only terminal service cleanup while preserving its actual resource release. */
func (s *delayedCloseServices) Close(ctx context.Context) error {
	close(s.entered)
	select {
	case <-s.release:
	case <-ctx.Done():
		return ctx.Err()
	}
	return errors.Join(s.SessionServices.Close(ctx), s.closeErr)
}

/* TestPublicClosePreservesReopenedSessionOwnership covers replacement ownership and host cleanup. */
func TestPublicClosePreservesReopenedSessionOwnership(t *testing.T) {
	for _, mode := range []string{"idle", "active", "cleanup_retry"} {
		t.Run(mode, func(t *testing.T) {
			ctx := context.Background()
			requests := make(chan modelObservation, 8)
			h, err := newHost(ctx, embeddedConfig(t, modelEndpoint(t, "unexpected model call", requests).URL))
			if err != nil {
				t.Fatal(err)
			}
			defer h.Close(ctx)
			dependencies := h.composition.dependencies()
			factory := dependencies.NewSessionServices
			entered, release := make(chan struct{}), make(chan struct{})
			var first, released atomic.Bool
			unblock := func() {
				if released.CompareAndSwap(false, true) {
					close(release)
				}
			}
			defer unblock()
			dependencies.NewSessionServices = func(ctx context.Context, snapshot vulpineruntime.AgentSessionSnapshot) (vulpineruntime.SessionServices, error) {
				services, err := factory(ctx, snapshot)
				if err != nil || !first.CompareAndSwap(false, true) {
					return services, err
				}
				var closeErr error
				if mode == "cleanup_retry" {
					closeErr = errors.New("injected terminal service error")
				}
				return &delayedCloseServices{SessionServices: services, entered: entered, release: release, closeErr: closeErr}, nil
			}
			h.composition.harness, err = vulpineruntime.NewRuntimeHarness(h.composition.store, dependencies)
			if err != nil {
				t.Fatal(err)
			}
			old, err := h.CreateSession(ctx, agent.SessionOptions{})
			if err != nil {
				t.Fatal(err)
			}
			done := make(chan error, 1)
			go func() { done <- old.Close(ctx) }()
			select {
			case <-entered:
			case err := <-done:
				t.Fatalf("old close returned before controlled cleanup: %v", err)
			}
			reopened, err := h.OpenSession(ctx, old.Info().ID, agent.SessionOptions{})
			if err != nil {
				unblock()
				<-done
				t.Fatal(err)
			}
			defer reopened.Close(ctx)
			h.mu.Lock()
			registeredBefore := h.sessions[reopened.Info().ID] == reopened
			h.mu.Unlock()
			if !registeredBefore {
				t.Fatal("reopened session was not registered")
			}
			unblock()
			closeErr := <-done
			if mode == "cleanup_retry" {
				requireFailure(t, closeErr, agent.CodeRecoveryRequired)
				if err := old.Close(ctx); err != nil {
					t.Fatal(err)
				}
			} else if closeErr != nil {
				t.Fatal(closeErr)
			}
			h.mu.Lock()
			registeredAfter := h.sessions[reopened.Info().ID] == reopened
			h.mu.Unlock()
			if !registeredAfter {
				t.Error("old close removed the replacement session")
			}
			if mode == "active" {
				cancelled := false
				result, runErr := reopened.Run(ctx, agent.RunRequest{Prompt: "cancel during host cleanup"}, agent.ObserverFunc(func(operation context.Context, event agent.Event) {
					if event.Kind != agent.EventRunStarted {
						return
					}
					closeErr := h.Close(operation)
					var failure *agent.Failure
					if !errors.As(closeErr, &failure) || failure.Code != agent.CodeSessionBusy || !failure.Retryable {
						t.Errorf("active host close=%v", closeErr)
					}
					cancelled = operation.Err() != nil
				}))
				if !cancelled || result.Status != agent.StatusCancelled || !errors.Is(runErr, context.Canceled) {
					t.Errorf("host cancellation=%v result=%+v err=%v", cancelled, result, runErr)
				}
			}
			if err := h.Close(ctx); err != nil {
				t.Errorf("host failed to close replacement: %v", err)
			}
			current := reopened.(*embeddedSession)
			current.mu.Lock()
			closed := current.closed
			current.mu.Unlock()
			if !closed {
				t.Error("host left replacement session open")
			}
			if err := old.Close(ctx); err != nil {
				t.Error(err)
			}
			if len(requests) != 0 {
				t.Error("host cleanup allowed unexpected model execution")
			}
		})
	}
}
