package main

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Zts0hg/foxharness/agent"
	"github.com/Zts0hg/foxharness/internal/app"
	"github.com/Zts0hg/foxharness/internal/llmconfig"
	"github.com/Zts0hg/foxharness/internal/packageconfig"
	"github.com/Zts0hg/foxharness/internal/packageinstall"
	"github.com/Zts0hg/foxharness/internal/packageloader"
	"github.com/Zts0hg/foxharness/internal/provider"
	"github.com/Zts0hg/foxharness/internal/schema"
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
	installTUIScenarioWithOptions(t, home, work, kind, nil, skillBody...)
}

/* installTUIScenarioWithOptions includes real manifest defaults in the installed entry. */
func installTUIScenarioWithOptions(t *testing.T, home, work, kind string, options *agent.RunOptions, skillBody ...string) {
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
	manifest.Entries[0].Options = options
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

/* scenarioApprovalPort records exactly what the interactive permission form receives. */
type scenarioApprovalPort struct {
	requests   []app.PermissionRequest
	allowFirst bool
}

/* RequestPermission permits one session grant when configured, then denies all other scopes. */
func (p *scenarioApprovalPort) RequestPermission(_ context.Context, request app.PermissionRequest) (app.PermissionResponse, error) {
	p.requests = append(p.requests, request)
	decision := app.PermissionDeny
	if p.allowFirst && len(p.requests) == 1 {
		decision = app.PermissionAllowSession
	}
	return app.PermissionResponse{CorrelationID: request.Correlation.ID, Decision: decision}, nil
}

/* openScenarioFixture binds a real TUI application to local model and permission fixtures. */
func openScenarioFixture(t *testing.T, config foxConfig, model provider.LLMProvider, permissions app.PermissionPort) tui.Runner {
	t.Helper()
	startup, err := newTUIStartupWithProviderFactory(t.Context(), config,
		tui.Interactions{Permissions: permissions, Questions: cancelQuestionPort{}, PlanReview: cancelPlanPort{}},
		func(llmconfig.ResolvedConfig) (provider.LLMProvider, error) { return model, nil }, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := startup.Close(context.Background()); err != nil {
			t.Error(err)
		}
	})
	return startup.Application
}

/* TestTUIScenarioPreparationApproval checks the actual display, review evidence and execution denial. */
func TestTUIScenarioPreparationApproval(t *testing.T) {
	for _, mode := range []app.PermissionMode{app.PermissionModeAsk, app.PermissionModeApprove} {
		t.Run(string(mode), func(t *testing.T) {
			home, work := t.TempDir(), t.TempDir()
			t.Setenv("HOME", home)
			installTUIScenarioFixture(t, home, work, "skill", "---\nhooks:\n  before: touch forbidden-marker\n---\nTask $0")
			port, model := &scenarioApprovalPort{}, &targetTUIProvider{}
			application := openScenarioFixture(t, scenarioChildConfig(work), model, port)
			application.UpdatePermissionMode(t.Context(), app.PermissionModeCommand{Mode: mode})
			if _, err := application.Run(t.Context(), app.RunCommand{Prompt: "only inspect the fixture"}, nil); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(work, "AGENTS.md"), []byte("do not create marker files"), 0600); err != nil {
				t.Fatal(err)
			}
			result, err := application.(app.ScenarioApplication).InvokeScenario(t.Context(), app.ScenarioCommand{EntryID: "fixture:run", Arguments: json.RawMessage(`["item one"]`)}, nil)
			if err == nil || result.Failure == nil || result.Failure.Code != "permission_denied" || len(port.requests) != 1 {
				t.Fatalf("approval requests=%v outcome=%+v err=%v", port.requests, result, err)
			}
			if _, err := os.Stat(filepath.Join(work, "forbidden-marker")); !os.IsNotExist(err) {
				t.Fatal("denied command ran")
			}
			action := port.requests[0].Action
			if !strings.Contains(action, "touch forbidden-marker") || !strings.Contains(action, "item one") {
				t.Errorf("approval action omitted the plan: %q", action)
			}
			if mode == app.PermissionModeApprove {
				for _, observation := range model.snapshot() {
					review := lastDirectUserMessage(observation.messages)
					if strings.Contains(review, "touch forbidden-marker") && strings.Contains(review, "[trusted user]\nonly inspect the fixture") &&
						strings.Contains(review, "[trusted project instruction]\ndo not create marker files") {
						return
					}
				}
				t.Fatal("review request lacked live user or project evidence")
			}
		})
	}
}

/* TestTUIScenarioForkGrantIncludesSkillArguments checks approval before delegating the changed task. */
func TestTUIScenarioForkGrantIncludesSkillArguments(t *testing.T) {
	home, work := t.TempDir(), t.TempDir()
	t.Setenv("HOME", home)
	installTUIScenarioFixture(t, home, work, "skill", "---\ncontext: fork\nagent: general-purpose\n---\nInspect $0")
	port := &scenarioApprovalPort{allowFirst: true}
	application := openScenarioFixture(t, scenarioChildConfig(work), &targetTUIProvider{}, port)
	scenarios := application.(app.ScenarioApplication)
	for index, args := range []string{`["first"]`, `["second"]`} {
		outcome, err := scenarios.InvokeScenario(t.Context(), app.ScenarioCommand{EntryID: "fixture:run", Arguments: json.RawMessage(args)}, nil)
		if index == 0 && (err != nil || len(outcome.Runs) != 1) {
			t.Fatalf("first task failed: %+v err=%v", outcome, err)
		}
		if index == 1 && (err == nil || len(outcome.Runs) != 0 || outcome.Failure == nil || outcome.Failure.Code != "permission_denied") {
			t.Errorf("different task reused the session grant, runs=%d err=%v", len(outcome.Runs), err)
		}
	}
	if len(port.requests) != 2 || !strings.Contains(port.requests[1].Action, "second") || !strings.Contains(port.requests[1].Action, "fork") {
		t.Fatalf("fork approval prompts=%+v", port.requests)
	}
}

/* deadlineScenarioProvider checks that the selected budget reaches the provider context. */
type deadlineScenarioProvider struct {
	seen chan time.Time
}

/* Generate supplies the default model options. */
func (p *deadlineScenarioProvider) Generate(ctx context.Context, messages []schema.Message, definitions []schema.ToolDefinition) (*provider.GenerateResponse, error) {
	return p.GenerateWithOptions(ctx, messages, definitions, provider.GenerateOptions{})
}

/* GenerateWithOptions records the actual deadline for the foreground task. */
func (p *deadlineScenarioProvider) GenerateWithOptions(ctx context.Context, messages []schema.Message, _ []schema.ToolDefinition, _ provider.GenerateOptions) (*provider.GenerateResponse, error) {
	prompt := lastDirectUserMessage(messages)
	if strings.HasPrefix(prompt, "Exact [") || strings.HasPrefix(prompt, "Execute fixture stage ") {
		deadline, _ := ctx.Deadline()
		p.seen <- deadline
	}
	return &provider.GenerateResponse{Message: &schema.Message{Role: schema.RoleAssistant, Content: "done"}}, nil
}

/* TestTUIScenarioBudgets permits positive bounds under the unlimited TUI default and preserves deadlines. */
func TestTUIScenarioBudgets(t *testing.T) {
	for _, kind := range []string{"skill", "worker"} {
		t.Run(kind, func(t *testing.T) {
			home, work := t.TempDir(), t.TempDir()
			timeout, turns := 30*time.Second, 2
			var defaults *agent.RunOptions
			args, stages := json.RawMessage(`[]`), 1
			if kind == "worker" {
				args, stages = json.RawMessage(`{}`), 2
			} else {
				defaults = &agent.RunOptions{Timeout: &timeout}
			}
			// Build the worker with the caller's Go caches. Installation uses the
			// explicit temporary home, and the application runs with that HOME.
			installTUIScenarioWithOptions(t, home, work, kind, defaults)
			t.Setenv("HOME", home)
			config := scenarioChildConfig(work)
			config.MaxTurns = 0
			model := &deadlineScenarioProvider{seen: make(chan time.Time, 16)}
			application := openScenarioFixture(t, config, model, denyPermissionPort{})
			for _, options := range []app.ScenarioOptions{{}, {MaxTurns: &turns, Timeout: &timeout}} {
				outcome, err := application.(app.ScenarioApplication).InvokeScenario(t.Context(), app.ScenarioCommand{EntryID: "fixture:run", Arguments: args, Options: options}, nil)
				if err != nil || len(outcome.Runs) != stages {
					t.Errorf("scenario options=%+v, runs=%d err=%v", options, len(outcome.Runs), err)
					continue
				}
				for range stages {
					select {
					case deadline := <-model.seen:
						if (defaults != nil || options.Timeout != nil) && (deadline.IsZero() || time.Until(deadline) > timeout) {
							t.Errorf("missing scenario timeout, got deadline %v", deadline)
						}
					default:
						t.Fatal("missing foreground provider request")
					}
				}
			}
		})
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
			installTUIScenarioFixture(t, home, work, kind)
			t.Setenv("HOME", home)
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
