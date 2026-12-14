package scenarioexec

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"testing"
	"time"

	"github.com/Zts0hg/foxharness/agent"
	"github.com/Zts0hg/foxharness/extension"
)

/* TestWorkerLocalStageCancellationReachesCore retains cancellation even when the workflow catches it. */
func TestWorkerLocalStageCancellationReachesCore(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	entry, binding, router := workflowFixture(t)
	started, stopped := make(chan struct{}), make(chan struct{})
	binding.Run = func(ctx context.Context, _ agent.RunRequest, _ agent.Observer) (agent.RunResult, error) {
		close(started)
		<-ctx.Done()
		close(stopped)
		return agent.RunResult{RunID: "cancelled-stage", Status: agent.StatusCancelled, Partial: true, FinalMessage: "retained"}, ctx.Err()
	}
	registration := extension.Registration{Package: "sample", Entries: []extension.EntryRegistration{{Name: entry.Info.Name, ArgumentsSchema: entry.Info.ArgumentsSchema, Run: func(outer context.Context, _ extension.Invocation, core extension.Core) (json.RawMessage, error) {
		local, stop := context.WithCancel(outer)
		defer stop()
		returned := make(chan error, 1)
		go func() { _, err := core.Run(local, agent.RunRequest{Prompt: "wait"}); returned <- err }()
		select {
		case <-started:
		case <-outer.Done():
			return nil, outer.Err()
		}
		stop()
		if err := <-returned; !errors.Is(err, context.Canceled) {
			t.Errorf("local cancellation = %v", err)
		}
		select {
		case <-stopped:
		case <-time.After(time.Second):
			t.Error("host stage outlived local Core.Run cancellation")
		}
		if outer.Err() != nil {
			t.Errorf("local cancellation ended the workflow: %v", outer.Err())
		}
		return json.RawMessage(`{"caught":true}`), nil
	}}}}
	left, right := net.Pipe()
	done := make(chan error, 1)
	go func() { done <- extension.Serve(ctx, right, right, registration) }()
	client := extension.NewClient(ctx, left, left, router.Callbacks())
	defer func() { client.Close(); <-done }()
	descriptor, err := registration.Descriptor()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.Initialize(ctx, extension.Initialization{WireVersion: extension.WireVersion, HostAPI: agent.APIVersion, Package: "sample", Expected: descriptor}); err != nil {
		t.Fatal(err)
	}
	entry.Worker = client
	result, err := invokeWorkflow(ctx, entry, binding, nil)
	if err == nil || result.Status != agent.StatusCancelled || len(result.Runs) != 1 || result.Runs[0].RunID != "cancelled-stage" || result.Runs[0].FinalMessage != "retained" || string(result.Output) != `{"caught":true}` {
		t.Fatalf("local cancellation lost canonical outcome: %#v / %v", result, err)
	}
}
