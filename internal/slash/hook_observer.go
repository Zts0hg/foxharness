package slash

import "context"

/* HookDiagnostic preserves an original nonterminal hook failure for one invocation. */
type HookDiagnostic struct {
	/* Phase identifies the before or after hook that actually ran. */
	Phase string
	/* Err is the original execution error before legacy wrappers discard it. */
	Err error
}

/* hookObserverKey keeps invocation diagnostics separate from global logging. */
type hookObserverKey struct{}

/* WithHookObserver supplies a synchronous failure observer without changing hook policy. */
func WithHookObserver(ctx context.Context, observer func(HookDiagnostic)) context.Context {
	return context.WithValue(ctx, hookObserverKey{}, observer)
}

/* hookObserver returns only the observer associated with this invocation context. */
func hookObserver(ctx context.Context) func(HookDiagnostic) {
	observer, _ := ctx.Value(hookObserverKey{}).(func(HookDiagnostic))
	return observer
}
