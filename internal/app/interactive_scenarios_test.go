package app

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"testing"

	vulpineruntime "github.com/Zts0hg/vulpine/internal/runtime"
)

/* scenarioExecutorFixture supplies controlled dispatch without bypassing the application stage body. */
type scenarioExecutorFixture struct {
	invoke func(context.Context, ScenarioCommand, ScenarioBinding, ScenarioSink) (ScenarioOutcome, error)
}

/* Catalog returns one explicit technical entry. */
func (*scenarioExecutorFixture) Catalog() ScenarioCatalog {
	return ScenarioCatalog{Entries: []ScenarioEntry{{ID: "fixture:run", Kind: "worker", ArgumentsSchema: json.RawMessage(`{"type":"object"}`)}}}
}

/* Invoke executes the controlled dispatch script. */
func (s *scenarioExecutorFixture) Invoke(ctx context.Context, c ScenarioCommand, b ScenarioBinding, sink ScenarioSink) (ScenarioOutcome, error) {
	return s.invoke(ctx, c, b, sink)
}

/* TestInteractiveScenarioFreezesBindingAndRejectsConflictingOperations holds two stages under one outer admission. */
func TestInteractiveScenarioFreezesBindingAndRejectsConflictingOperations(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	entered, release := make(chan struct{}), make(chan struct{})
	var a *InteractiveRuntimeApplication
	var specs []vulpineruntime.RunSpec
	before, after, mutations := 0, 0, 0
	runner := coreLibraryBaselineSession(func(_ context.Context, spec vulpineruntime.RunSpec) (vulpineruntime.RunResult, error) {
		specs = append(specs, spec)
		return vulpineruntime.RunResult{SessionID: "frozen", RunID: "run"}, nil
	})
	executor := &scenarioExecutorFixture{invoke: func(ctx context.Context, command ScenarioCommand, binding ScenarioBinding, _ ScenarioSink) (ScenarioOutcome, error) {
		if command.EntryID != "fixture:run" || string(command.Arguments) != `{"value":" a b "}` || binding.State.Session.ID != "frozen" {
			t.Errorf("binding=%#v command=%#v", binding, command)
		}
		first, err := binding.Run(ctx, RunCommand{Prompt: "stage one"}, nil)
		if err != nil {
			return ScenarioOutcome{}, err
		}
		close(entered)
		select {
		case <-release:
		case <-ctx.Done():
			return ScenarioOutcome{}, ctx.Err()
		}
		second, err := binding.Run(ctx, RunCommand{Prompt: "stage two"}, nil)
		return ScenarioOutcome{Status: "succeeded", Runs: []ScenarioRunResult{{Run: first}, {Run: second}}}, err
	}}
	var err error
	a, err = NewInteractiveRuntimeApplication(InteractiveRuntimeApplicationConfig{Initial: InteractiveRuntimeBinding{Session: runner, State: func() InteractiveSessionState {
		return InteractiveSessionState{Session: SessionInfo{ID: "frozen", Directory: "/frozen"}}
	}, Scenarios: executor, BeforeRun: func(context.Context, RunCommand) error { before++; return nil }, AfterRun: func(context.Context, vulpineruntime.RunResult, error) { after++ }, Compact: func(context.Context, CompactCommand) (CompactOutcome, error) {
		mutations++
		return CompactOutcome{}, nil
	}, Rewind: func(context.Context, RewindCommand) RewindOutcome { mutations++; return RewindOutcome{} }, RestoreLatestInput: func(context.Context) (RestoreInputOutcome, error) { mutations++; return RestoreInputOutcome{}, nil }}, NewSession: func(context.Context) (InteractiveRuntimeBinding, error) {
		mutations++
		return InteractiveRuntimeBinding{}, nil
	}, Model: "first", Effort: "high", CollaborationMode: "default", RunSpec: vulpineruntime.RunSpec{AllowedTools: []string{"read_file"}}, Permissions: &interactivePermissionStub{}})
	if err != nil {
		t.Fatal(err)
	}
	if catalog := a.ScenarioCatalog(); len(catalog.Entries) != 1 {
		t.Fatalf("catalog=%#v", catalog)
	}
	type finished struct {
		result ScenarioOutcome
		err    error
	}
	done := make(chan finished, 1)
	go func() {
		result, err := a.InvokeScenario(ctx, ScenarioCommand{EntryID: "fixture:run", Arguments: json.RawMessage(`{"value":" a b "}`)}, nil)
		done <- finished{result, err}
	}()
	<-entered
	for name, operation := range map[string]func() error{
		"run": func() error { _, err := a.Run(ctx, RunCommand{Prompt: "conflict"}, nil); return err },
		"scenario": func() error {
			_, err := a.InvokeScenario(ctx, ScenarioCommand{EntryID: "fixture:run"}, nil)
			return err
		},
		"session": func() error { _, err := a.NewSession(ctx, NewSessionCommand{}); return err },
		"compact": func() error { _, err := a.Compact(ctx, CompactCommand{}); return err },
		"restore": func() error { _, err := a.RestoreLatestInput(ctx); return err },
	} {
		var failure *ScenarioFailure
		if err := operation(); !errors.As(err, &failure) || failure.Code != "session_busy" {
			t.Errorf("%s conflict=%v", name, err)
		}
	}
	if outcome := a.Rewind(ctx, RewindCommand{}); outcome.Error == "" {
		t.Error("rewind entered an active scenario")
	}
	if _, err := a.UpdateModel(ctx, ModelCommand{Model: "future"}); err != nil {
		t.Fatal(err)
	}
	a.UpdateEffort(ctx, EffortCommand{Effort: "low"})
	a.UpdateCollaborationMode(ctx, CollaborationCommand{Mode: "formal-plan"})
	close(release)
	result := <-done
	if result.err != nil || len(result.result.Runs) != 2 || before != 2 || after != 2 || mutations != 0 {
		t.Fatalf("result=%#v hooks=%d/%d mutations=%d err=%v", result.result, before, after, mutations, result.err)
	}
	for _, spec := range specs {
		if spec.Model != "first" || spec.Effort != "high" || spec.SessionID != "frozen" || spec.CollaborationMode != "default" || !reflect.DeepEqual(spec.AllowedTools, []string{"read_file"}) {
			t.Fatalf("active selection changed=%#v", spec)
		}
	}
	if _, err := a.Run(ctx, RunCommand{Prompt: "future run"}, nil); err != nil {
		t.Fatal(err)
	}
	if specs[2].Model != "future" || specs[2].Effort != "low" || specs[2].CollaborationMode != "formal-plan" {
		t.Fatalf("future selection not applied=%#v", specs[2])
	}
}

/* TestInteractiveScenarioCancellationReachesPreparationAndReleasesAdmission does not invent a model stage. */
func TestInteractiveScenarioCancellationReachesPreparationAndReleasesAdmission(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	executor := &scenarioExecutorFixture{invoke: func(ctx context.Context, _ ScenarioCommand, _ ScenarioBinding, _ ScenarioSink) (ScenarioOutcome, error) {
		cancel()
		<-ctx.Done()
		return ScenarioOutcome{Status: "cancelled"}, ctx.Err()
	}}
	a, err := NewInteractiveRuntimeApplication(InteractiveRuntimeApplicationConfig{Initial: InteractiveRuntimeBinding{Session: &interactiveRuntimeSessionStub{result: vulpineruntime.RunResult{RunID: "after"}}, State: func() InteractiveSessionState { return InteractiveSessionState{} }, Scenarios: executor}, Permissions: &interactivePermissionStub{}})
	if err != nil {
		t.Fatal(err)
	}
	result, err := a.InvokeScenario(ctx, ScenarioCommand{EntryID: "fixture:run"}, nil)
	if !errors.Is(err, context.Canceled) || result.Status != "cancelled" || len(result.Runs) != 0 {
		t.Fatalf("cancelled=%#v/%v", result, err)
	}
	if _, err := a.Run(context.Background(), RunCommand{Prompt: "after cancellation"}, nil); err != nil {
		t.Fatal(err)
	}
}
