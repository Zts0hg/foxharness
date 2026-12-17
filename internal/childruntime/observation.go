package childruntime

import (
	"context"

	vulpineruntime "github.com/Zts0hg/vulpine/internal/runtime"
)

/* ChildObservation captures canonical child evidence before legacy report adaptation. */
type ChildObservation struct {
	/* Observer receives live correlated runtime facts in their original order. */
	Observer vulpineruntime.RunObserver
	/* Completed receives the full result and final outer error after runtime cleanup. It runs only when runtime.ChildRunner was entered; earlier adapter failures return normally. */
	Completed func(vulpineruntime.ChildRunResult, error)
}

/* childObservationKey scopes observation to one invocation context. */
type childObservationKey struct{}

/* WithChildObservation attaches immutable observation ports without changing legacy signatures. */
func WithChildObservation(ctx context.Context, observation ChildObservation) context.Context {
	return context.WithValue(ctx, childObservationKey{}, observation)
}

/* observationFromContext resolves only this invocation's optional observer. */
func observationFromContext(ctx context.Context) ChildObservation {
	observation, _ := ctx.Value(childObservationKey{}).(ChildObservation)
	return observation
}

/* complete delivers owned result slices without changing the canonical outcome. */
func (o ChildObservation) complete(result vulpineruntime.ChildRunResult, err error) {
	if o.Completed == nil {
		return
	}
	result.Runtime.ArtifactPaths = append([]string(nil), result.Runtime.ArtifactPaths...)
	result.Runtime.Warnings = append([]vulpineruntime.RunWarning(nil), result.Runtime.Warnings...)
	o.Completed(result, err)
}
