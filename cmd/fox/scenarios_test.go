package main

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Zts0hg/foxharness/agent"
	"github.com/Zts0hg/foxharness/internal/app"
	"github.com/Zts0hg/foxharness/internal/llmconfig"
	"github.com/Zts0hg/foxharness/internal/packageconfig"
	"github.com/Zts0hg/foxharness/internal/packageinstall"
	"github.com/Zts0hg/foxharness/internal/packageloader"
	"github.com/Zts0hg/foxharness/internal/provider"
	"github.com/Zts0hg/foxharness/internal/tui"
)

/* scenarioSinkFunc adapts synchronous scenario observations for composition tests. */
type scenarioSinkFunc func(context.Context, app.ScenarioNotification)

/* NotifyScenario preserves the application's scenario observation boundary. */
func (f scenarioSinkFunc) NotifyScenario(ctx context.Context, event app.ScenarioNotification) {
	f(ctx, event)
}

/* installTUIScenarioFixture creates an independently maintained generic package in test-owned storage. */
func installTUIScenarioFixture(t *testing.T, home, work, kind string, skillBody ...string) {
	t.Helper()
	source := t.TempDir()
	manifest := packageconfig.Manifest{ManifestVersion: 1, Name: "fixture", Version: "1.0.0", HostAPI: packageconfig.VersionRange{MinInclusive: "1.0.0", MaxExclusive: "2.0.0"}}
	if kind == "worker" {
		build := exec.Command("go", "build", "-o", filepath.Join(source, "worker"), "../../internal/testsupport/scenariofixture/worker")
		if output, err := build.CombinedOutput(); err != nil {
			t.Fatalf("worker fixture: %v\n%s", err, output)
		}
		manifest.Worker = &packageconfig.Worker{Command: []string{"./worker", "--two-stage"}}
		manifest.Entries = []packageconfig.Entry{{Name: "run", Kind: "worker", ArgumentsSchema: json.RawMessage(`{"type":"object"}`)}}
		manifest.Tools = []packageconfig.Tool{{Name: "echo", InputSchema: json.RawMessage(`{"type":"object"}`)}}
	} else {
		if err := os.MkdirAll(filepath.Join(source, "skills", "task"), 0700); err != nil {
			t.Fatal(err)
		}
		body := "---\ndescription: generic fixture\nallowed-tools: []\n---\nExact [$0][$1][$2]"
		if len(skillBody) > 0 {
			body = skillBody[0]
		}
		if err := os.WriteFile(filepath.Join(source, "skills", "task", "SKILL.md"), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
		manifest.Skills = []string{"skills"}
		manifest.Entries = []packageconfig.Entry{{Name: "run", Kind: "skill", Path: "skills/task/SKILL.md"}}
	}
	raw, err := json.Marshal(manifest)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(source, packageconfig.ManifestFile), raw, 0600); err != nil {
		t.Fatal(err)
	}
	stores, err := packageconfig.OpenStores(home, work)
	if err != nil {
		t.Fatal(err)
	}
	defer stores.Close()
	manager := packageinstall.Manager{Stores: stores, Acquirer: packageinstall.Acquirer{Probe: packageloader.CandidateProbe{}}}
	if _, err := manager.Install(context.Background(), agent.ScopeProject, agent.PackageSource{Kind: agent.SourceLocal, Path: source}); err != nil {
		t.Fatal(err)
	}
}

/* TestTUIScenarioRestoresInvocationAfterRestart checks the real session log and the resumed TUI. */
func TestTUIScenarioRestoresInvocationAfterRestart(t *testing.T) {
	ctx := context.Background()
	home, work := t.TempDir(), t.TempDir()
	t.Setenv("HOME", home)
	installTUIScenarioFixture(t, home, work, "skill")
	model := &systemPromptTUIProvider{}
	open := func(id string) tui.Startup {
		t.Helper()
		config := foxConfig{WorkDir: work, SessionID: id, Model: "fixture", MaxTurns: 4,
			ResolvedLLM: llmconfig.ResolvedConfig{Protocol: "openai", BaseURL: "https://example.test", Model: "fixture"}}
		startup, err := newTUIStartupWithProviderFactory(ctx, config, tui.Interactions{
			Permissions: denyPermissionPort{}, Questions: cancelQuestionPort{}, PlanReview: cancelPlanPort{},
		}, func(llmconfig.ResolvedConfig) (provider.LLMProvider, error) { return model, nil }, nil)
		if err != nil {
			t.Fatal(err)
		}
		return startup
	}

	const args = `["RPC", "two  words", ""]`
	const expanded = "Exact [RPC][two  words][]"
	const display = "Scenario: fixture:run  " + args
	startup := open("")
	id := startup.Application.State().Session.ID
	outcome, err := startup.Application.(app.ScenarioApplication).InvokeScenario(ctx, app.ScenarioCommand{
		EntryID: "fixture:run", Arguments: json.RawMessage(args),
	}, nil)
	if closeErr := startup.Close(ctx); closeErr != nil {
		t.Fatal(closeErr)
	}
	if err != nil || outcome.Status != "succeeded" || model.systemPromptForUser(expanded) == "" {
		t.Fatalf("expected the model to receive %q, outcome=%+v err=%v", expanded, outcome, err)
	}

	resumed := open(id)
	defer resumed.Close(ctx)
	records, err := resumed.Application.Conversation(ctx)
	if err != nil || len(records) == 0 || records[0].Content != expanded || records[0].HumanContent() != display {
		t.Errorf("restored conversation=%+v err=%v", records, err)
	}
	view := tui.NewModel(ctx, resumed.Application, tui.Config{}).View()
	if strings.Count(view, display) != 1 || strings.Contains(view, expanded) {
		t.Errorf("expected one original invocation on resume:\n%s", view)
	}
}

/* TestTUIScenarioPreparationRetainsFrozenPermissionAndFormalPlanRestrictions checks policy before shell or model effects. */
func TestTUIScenarioPreparationRetainsFrozenPermissionAndFormalPlanRestrictions(t *testing.T) {
	for _, mode := range []string{"future-permission", "formal-hook", "formal-empty-tools"} {
		t.Run(mode, func(t *testing.T) {
			home, work := t.TempDir(), t.TempDir()
			t.Setenv("HOME", home)
			body := "---\nhooks:\n  before: touch forbidden-marker\n---\nfixture task"
			if mode == "formal-empty-tools" {
				body = "---\nallowed-tools: []\n---\nfixture task"
			}
			installTUIScenarioFixture(t, home, work, "skill", body)
			model := &targetTUIProvider{}
			config := foxConfig{WorkDir: work, Model: "initial", MaxTurns: 4, ResolvedLLM: llmconfig.ResolvedConfig{Protocol: "openai", BaseURL: "https://example.test", Model: "initial"}}
			startup, err := newTUIStartupWithProviderFactory(context.Background(), config, tui.Interactions{Permissions: denyPermissionPort{}, Questions: cancelQuestionPort{}, PlanReview: cancelPlanPort{}}, func(llmconfig.ResolvedConfig) (provider.LLMProvider, error) { return model, nil }, nil)
			if err != nil {
				t.Fatal(err)
			}
			defer startup.Close(context.Background())
			if mode != "future-permission" {
				startup.Application.UpdateCollaborationMode(context.Background(), app.CollaborationCommand{Mode: "formal_plan"})
			}
			result, err := startup.Application.(app.ScenarioApplication).InvokeScenario(context.Background(), app.ScenarioCommand{EntryID: "fixture:run", Arguments: json.RawMessage(`[]`)}, scenarioSinkFunc(func(ctx context.Context, event app.ScenarioNotification) {
				if mode == "future-permission" && string(event.Fact.Kind) == "invocation_started" {
					startup.Application.ActivateFullAccess(ctx, app.FullAccessCommand{})
				}
			}))
			want := "permission_denied"
			if mode == "formal-empty-tools" {
				want = "invalid_arguments"
			}
			if err == nil || result.Failure == nil || result.Failure.Code != want || len(result.Runs) != 0 {
				t.Fatalf("policy outcome=%#v/%v", result, err)
			}
			if _, err := os.Stat(filepath.Join(work, "forbidden-marker")); !os.IsNotExist(err) {
				t.Fatal("refused preparation executed")
			}
			if len(model.snapshot()) != 0 {
				t.Fatal("refused scenario reached model")
			}
		})
	}
}

/* TestTUIScenariosUseCurrentSessionCompleteStagesAndFrozenFutureSelections exercises real startup composition. */
func TestTUIScenariosUseCurrentSessionCompleteStagesAndFrozenFutureSelections(t *testing.T) {
	for _, kind := range []string{"skill", "worker"} {
		t.Run(kind, func(t *testing.T) {
			home, work := t.TempDir(), t.TempDir()
			t.Setenv("HOME", home)
			installTUIScenarioFixture(t, home, work, kind)
			models := map[string]*targetTUIProvider{"initial": {}, "future": {}}
			config := foxConfig{WorkDir: work, Model: "initial", EffortOverride: "high", MaxTurns: 4, ResolvedLLM: llmconfig.ResolvedConfig{Protocol: "openai", BaseURL: "https://example.test", Model: "initial"}}
			startup, err := newTUIStartupWithProviderFactory(context.Background(), config, tui.Interactions{Permissions: denyPermissionPort{}, Questions: cancelQuestionPort{}, PlanReview: cancelPlanPort{}}, func(config llmconfig.ResolvedConfig) (provider.LLMProvider, error) { return models[config.Model], nil }, nil)
			if err != nil {
				t.Fatal(err)
			}
			defer startup.Close(context.Background())
			scenarios, ok := startup.Application.(app.ScenarioApplication)
			if !ok {
				t.Fatal("scenario application port is absent")
			}
			catalog := scenarios.ScenarioCatalog()
			if len(catalog.Entries) != 1 || catalog.Entries[0].ID != "fixture:run" {
				t.Fatalf("startup catalog=%#v", catalog)
			}
			before := startup.Application.State()
			arguments := json.RawMessage(`["","a b","literal\"quote"]`)
			if kind == "worker" {
				arguments = json.RawMessage(`{}`)
			}
			var events []app.ScenarioNotification
			result, err := scenarios.InvokeScenario(context.Background(), app.ScenarioCommand{EntryID: "fixture:run", Arguments: arguments, Options: app.ScenarioOptions{AllowedTools: []string{}}}, scenarioSinkFunc(func(ctx context.Context, event app.ScenarioNotification) {
				events = append(events, event)
				if string(event.Fact.Kind) == "invocation_started" {
					if _, err := startup.Application.UpdateModel(ctx, app.ModelCommand{Model: "future"}); err != nil {
						t.Error(err)
					}
					startup.Application.UpdateEffort(ctx, app.EffortCommand{Effort: "low"})
					startup.Application.UpdateCollaborationMode(ctx, app.CollaborationCommand{Mode: "formal_plan"})
					if _, err := startup.Application.Run(ctx, app.RunCommand{Prompt: "must reject"}, nil); err == nil {
						t.Error("scenario allowed recursive ordinary run")
					}
				}
			}))
			want := 1
			if kind == "worker" {
				want = 2
			}
			if err != nil || result.Status != "succeeded" || len(result.Runs) != want {
				t.Fatalf("scenario=%#v/%v", result, err)
			}
			for _, stage := range result.Runs {
				if stage.Run.SessionID != before.Session.ID || stage.Run.RunID == "" || stage.Run.MetricsPath == "" || stage.Run.FinalMessage == "" {
					t.Fatalf("stage=%#v", stage)
				}
			}
			for i, event := range events {
				if event.Sequence != uint64(i+1) || event.InvocationID != result.InvocationID || event.EntryID != "fixture:run" {
					t.Fatalf("event=%#v", event)
				}
			}
			if len(models["future"].snapshot()) != 0 {
				t.Fatal("future provider replaced active invocation")
			}
			foreground := 0
			for _, request := range models["initial"].snapshot() {
				task := lastDirectUserMessage(request.messages)
				if strings.HasPrefix(task, "Exact [") || strings.HasPrefix(task, "Execute fixture stage ") {
					foreground++
					if request.options.Effort != "high" || len(request.definitions) != 0 {
						t.Errorf("frozen request=%#v", request)
					}
				}
			}
			if foreground != want {
				t.Fatalf("foreground stages=%d want=%d", foreground, want)
			}
			if kind == "skill" && !strings.Contains(result.Runs[0].Run.FinalMessage, `Exact [][a b][literal"quote]`) {
				t.Fatalf("structured arguments=%s", result.Runs[0].Run.FinalMessage)
			}
			if kind == "worker" {
				history, err := startup.Application.ProjectInputHistory(context.Background(), 2)
				if err != nil || len(history) != 2 || history[0] != "Scenario: fixture:run  {}" || history[1] != "Scenario: fixture:run  (stage 2)" {
					t.Fatalf("expected one invocation and one continuation, got %q, err=%v", history, err)
				}
			}
			if state := startup.Application.State(); state.Session.ID != before.Session.ID || state.Model != "future" || state.Effort != "low" {
				t.Fatalf("future state=%#v", state)
			}
		})
	}
}
