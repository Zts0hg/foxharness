package runtime

import (
	"context"
	"reflect"
	"testing"
	"time"

	"github.com/Zts0hg/foxharness/internal/engine"
	"github.com/Zts0hg/foxharness/internal/session"
)

/* TestEmbeddedProfileResolvesExplicitReusableDefaults freezes the additive profile independently of seven old snapshots. */
func TestEmbeddedProfileResolvesExplicitReusableDefaults(t *testing.T) {
	p, err := ResolveProfile(Embedded)
	if err != nil {
		t.Fatal(err)
	}
	want := ProfileSnapshot{Name: Embedded, SessionLifecycle: "explicit_multi_run", SessionSource: session.SOURCEEmbedded, ExplicitSession: true, ForceNewSession: true, WorkspaceScope: "host_fixed", ModelScope: "configured_per_run", ContextBudgetPolicy: "selected_model", ModelStreaming: true, ModelDeltaObservation: true, DefaultMaxTurns: 20, MaxTurnsCeiling: 200, TurnLimitMutable: true, DefaultTaskTimeout: 5 * time.Minute, TaskTimeoutMutable: true, Scheduling: "session_serial", ToolCeiling: "bash,delegate_task,edit_file,read_file,read_todo,skill,update_todo,write_file", PermissionPolicy: "host_approval", ThinkingMutable: true, MemoryPolicy: "session_only", CompactionPolicy: "automatic", ExtractionPolicy: "none", ObservationPolicy: "ordered_lifecycle_and_deltas", MaxDelegationDepth: 1}
	if p.Snapshot() != want {
		t.Fatalf("embedded profile=%#v", p.Snapshot())
	}
	run, err := p.Resolve(RunSpec{Prompt: "task", Model: "configured-model", WorkDir: "/workspace"})
	if err != nil || run.Snapshot().MaxTurns != 20 || run.Snapshot().TaskTimeout != 5*time.Minute || run.Snapshot().Model != "configured-model" {
		t.Fatalf("defaults=%#v/%v", run.Snapshot(), err)
	}
	for _, spec := range []RunSpec{{SessionID: "explicit"}, {ForceNewSession: true}} {
		if _, err := p.Resolve(spec); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := p.Resolve(RunSpec{ContinueLatest: true}); err == nil {
		t.Fatal("embedded selected an implicit latest session")
	}
}

/* TestEmbeddedProfileValidatesPositiveBoundsAndToolNarrowing covers the explicit 200-turn ceiling. */
func TestEmbeddedProfileValidatesPositiveBoundsAndToolNarrowing(t *testing.T) {
	p, err := ResolveProfile(Embedded)
	if err != nil {
		t.Fatal(err)
	}
	for _, value := range []int{1, 20, 200} {
		run, err := p.Resolve(RunSpec{MaxTurns: &value, TaskTimeout: durationValue(time.Second), AllowedTools: []string{}})
		if err != nil || run.Snapshot().MaxTurns != value || run.AllowedTools() == nil || len(run.AllowedTools()) != 0 {
			t.Fatalf("bounded=%#v/%v", run, err)
		}
	}
	for _, value := range []int{-1, 0, 201} {
		if _, err := p.Resolve(RunSpec{MaxTurns: &value}); err == nil {
			t.Fatalf("accepted turns %d", value)
		}
	}
	for _, value := range []time.Duration{-time.Second, 0} {
		if _, err := p.Resolve(RunSpec{TaskTimeout: &value}); err == nil {
			t.Fatalf("accepted timeout %v", value)
		}
	}
	run, err := p.Resolve(RunSpec{AllowedTools: []string{"read_file", "not-configured"}})
	if err != nil || !reflect.DeepEqual(run.AllowedTools(), []string{"read_file"}) {
		t.Fatalf("tools=%v/%v", run.AllowedTools(), err)
	}
}

/* TestEmbeddedRuntimeSupportsExplicitMultiRunAndOpen exercises real core admission with changed per-run models. */
func TestEmbeddedRuntimeSupportsExplicitMultiRunAndOpen(t *testing.T) {
	store := newLifecycleStore()
	var assemblies []RunAssembly
	harness, err := NewRuntimeHarness(store, successfulHarnessDependencies(&assemblies))
	if err != nil {
		t.Fatal(err)
	}
	s, err := harness.CreateSession(context.Background(), Embedded, SessionOptions{WorkDir: "/workspace"})
	if err != nil {
		t.Fatal(err)
	}
	id := s.Snapshot().ID
	if s.Snapshot().Source != session.SOURCEEmbedded {
		t.Fatalf("source=%q", s.Snapshot().Source)
	}
	for _, model := range []string{"first", "second"} {
		result, err := s.Run(context.Background(), RunSpec{Prompt: "task", Model: model, WorkDir: "/workspace", AllowedTools: []string{}})
		if err != nil || result.RunID == "" || result.SessionID != id {
			t.Fatalf("run=%#v/%v", result, err)
		}
	}
	models := map[string]bool{}
	for _, assembly := range assemblies {
		models[assembly.Spec.Model] = true
		if assembly.Run.Profile != Embedded || assembly.Spec.MaxTurns != 20 || assembly.Spec.TaskTimeout != 5*time.Minute {
			t.Fatalf("assembly=%#v", assembly)
		}
	}
	if len(models) != 2 || !models["first"] || !models["second"] {
		t.Fatalf("models=%v", models)
	}
	if err := s.Close(context.Background()); err != nil {
		t.Fatal(err)
	}
	opened, err := harness.OpenSession(context.Background(), Embedded, id)
	if err != nil {
		t.Fatal(err)
	}
	defer opened.Close(context.Background())
	if opened.Snapshot().ID != id {
		t.Fatalf("opened=%#v", opened.Snapshot())
	}
}

/* TestEmbeddedChildRequiresPermissionAndInheritsFrozenCeilings preserves depth-one core authority. */
func TestEmbeddedChildRequiresPermissionAndInheritsFrozenCeilings(t *testing.T) {
	for _, hasPermission := range []bool{false, true} {
		store := newLifecycleStore()
		calls := 0
		dependencies := successfulHarnessDependencies(nil)
		dependencies.NewModel = func(_ context.Context, assembly RunAssembly) (engine.ModelInvoker, error) {
			calls++
			if !reflect.DeepEqual(assembly.AllowedTools, []string{"read_file"}) || assembly.Spec.Model != "frozen" || assembly.Spec.MaxTurns != 5 {
				t.Errorf("child assembly=%#v", assembly)
			}
			return runtimeModelInvokerFunc(func(context.Context, engine.RunContext) (engine.ModelResult, error) {
				return completedModelResult(), nil
			}), nil
		}
		harness, err := NewRuntimeHarness(store, dependencies)
		if err != nil {
			t.Fatal(err)
		}
		parent, err := harness.CreateSession(context.Background(), Embedded, SessionOptions{WorkDir: "/workspace"})
		if err != nil {
			t.Fatal(err)
		}
		var permission PermissionScope
		if hasPermission {
			permission = &recordingPermissionScope{child: &recordingPermissionScope{leaf: true}}
		}
		scope, err := parent.BeginRun(context.Background(), RunSpec{Prompt: "parent", Model: "frozen", WorkDir: "/workspace", MaxTurns: intValue(5), AllowedTools: []string{"delegate_task", "read_file"}, Permission: permission})
		if err != nil {
			t.Fatal(err)
		}
		runner, err := parent.NewChildRunner(scope)
		if err != nil {
			t.Fatal(err)
		}
		request := ChildRunRequest{InvocationID: "child", Task: "inspect", Depth: 1, MaxTurns: intValue(5), AllowedTools: []string{"read_file", "write_file", "delegate_task"}}
		result, err := runner.Run(context.Background(), request)
		if !hasPermission {
			if err == nil || calls != 0 || result.Status != ChildFailed || result.Runtime.Outcome.ErrorKind != "permission" {
				t.Fatalf("unapproved child=%#v/%v calls=%d", result, err, calls)
			}
		} else if err != nil || calls != 1 || result.Status != ChildSucceeded {
			t.Fatalf("approved child=%#v/%v calls=%d", result, err, calls)
		}
		request.Depth = 2
		before := calls
		if _, err := runner.Run(context.Background(), request); err == nil || calls != before {
			t.Fatal("recursive child admitted")
		}
		if err := parent.FinishRun(scope); err != nil {
			t.Fatal(err)
		}
		if err := parent.Close(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
}
