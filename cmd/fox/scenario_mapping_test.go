package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/Zts0hg/foxharness/internal/app"
	"github.com/Zts0hg/foxharness/internal/engine"
	foxruntime "github.com/Zts0hg/foxharness/internal/runtime"
	"testing"
)

/* TestScenarioToolFailureObservationRetainsErrorAttribution preserves tool-level failures without changing run status. */
func TestScenarioToolFailureObservationRetainsErrorAttribution(t *testing.T) {
	var got app.ScenarioNotification
	sink := scenarioNotificationSink{observer: scenarioObserver(scenarioSinkFunc(func(_ context.Context, event app.ScenarioNotification) { got = event }))}
	sink.Notify(context.Background(), app.Notification{Kind: app.NotificationToolResult, SessionID: "session", RunID: "run", CallID: "call", Name: "tool", Content: "tool failed", IsError: true})
	if !got.Fact.IsError || got.Failure == nil || got.Failure.CallID != "call" || got.Failure.RunID != "run" {
		t.Fatalf("tool failure observation lost: %+v", got)
	}
}

/* TestScenarioObservationPreservesRuntimeCause exercises the full application projection and scenario adapter chain. */
func TestScenarioObservationPreservesRuntimeCause(t *testing.T) {
	for _, tc := range []struct {
		name  string
		cause error
		want  string
	}{
		{"wrapped_timeout", fmt.Errorf("provider: %w", context.DeadlineExceeded), "cancelled"},
		{"cancelled", context.Canceled, "cancelled"},
		{"same_text", errors.New("context deadline exceeded"), "execution_failed"},
		{"ordinary", errors.New("provider rejected request"), "execution_failed"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var got app.ScenarioNotification
			sink := scenarioNotificationSink{observer: scenarioObserver(scenarioSinkFunc(func(_ context.Context, event app.ScenarioNotification) { got = event }))}
			fact := app.MapRuntimeFact(foxruntime.RuntimeFact{SessionID: "session", RunID: "run", Cause: tc.cause, Fact: engine.Fact{Kind: engine.FactRunError, Content: tc.cause.Error(), IsError: true}})
			sink.Notify(context.Background(), fact)
			if got.Failure == nil || got.Failure.Code != tc.want || !errors.Is(got.Failure, tc.cause) || got.Failure.Message != tc.cause.Error() || got.Fact.RunID != "run" {
				t.Fatalf("cause lost through application mapping: %+v failure=%+v", got, got.Failure)
			}
			payload, err := json.Marshal(fact)
			if err != nil {
				t.Fatal(err)
			}
			var fields map[string]json.RawMessage
			if err = json.Unmarshal(payload, &fields); err != nil {
				t.Fatal(err)
			}
			if _, exists := fields["Cause"]; exists {
				t.Fatalf("serialized process-local error: %s", payload)
			}
		})
	}
}
