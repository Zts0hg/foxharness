package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Zts0hg/foxharness/agent"
	"github.com/Zts0hg/foxharness/fox"
	"github.com/Zts0hg/foxharness/internal/app"
	"github.com/Zts0hg/foxharness/internal/childruntime"
	"github.com/Zts0hg/foxharness/internal/llmconfig"
	"github.com/Zts0hg/foxharness/internal/permission"
	"github.com/Zts0hg/foxharness/internal/provider"
	foxruntime "github.com/Zts0hg/foxharness/internal/runtime"
	"github.com/Zts0hg/foxharness/internal/schema"
	"github.com/Zts0hg/foxharness/internal/session"
	"github.com/Zts0hg/foxharness/internal/subagent"
	"github.com/Zts0hg/foxharness/internal/tui"
)

/* scenarioChildConfig configures the real TUI child adapter with a controlled provider. */
func scenarioChildConfig(work string) foxConfig {
	return foxConfig{WorkDir: work, Model: "fixture", MaxTurns: 4,
		ResolvedLLM:    llmconfig.ResolvedConfig{Protocol: "openai", BaseURL: "https://example.test", Model: "fixture"},
		NewChildRunner: func(c childruntime.Config) subagent.Runner { return newChildRunner(c) },
	}
}

/* assertScenarioChildHistoryUntrusted checks active labels, then reopens the child through the TUI and preserves a new direct user's authority. */
func assertScenarioChildHistoryUntrusted(t *testing.T, home, work, id string, parent permission.Evidence) {
	t.Helper()
	store := session.NewFileStoreWithHome(work, home)
	stored, err := store.Open(session.ID(id))
	if err != nil {
		t.Fatal(err)
	}
	messages, err := session.NewMessageLog(stored).LoadMessages()
	if err != nil {
		t.Fatal(err)
	}
	active := permission.BuildChildEvidence(parent, messages, permission.Request{})
	if strings.Contains(active.Trusted, scenarioAuthorityMarker) || !strings.Contains(active.Untrusted, scenarioAuthorityMarker) {
		t.Fatalf("active child labels: trusted=%s untrusted=%s", active.Trusted, active.Untrusted)
	}
	cfg := scenarioChildConfig(work)
	cfg.SessionID = id
	startup, err := newTUIStartupWithProviderFactory(context.Background(), cfg,
		tui.Interactions{Permissions: denyPermissionPort{}, Questions: cancelQuestionPort{}, PlanReview: cancelPlanPort{}},
		func(llmconfig.ResolvedConfig) (provider.LLMProvider, error) { return &targetTUIProvider{}, nil }, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer startup.Close(context.Background())
	if startup.Application.State().Session.ID != id {
		t.Fatal("TUI did not reopen the child")
	}
	if _, err := startup.Application.Run(context.Background(), app.RunCommand{Prompt: "DIRECT_USER_MARKER inspect only"}, nil); err != nil {
		t.Fatal(err)
	}
	assertScenarioEvidenceUntrusted(t, home, work, id)
}

/* TestTUIForkScenarioPersistsUntrustedChildTask covers installed skill forks and supported interactive continuation. */
func TestTUIForkScenarioPersistsUntrustedChildTask(t *testing.T) {
	home, work := t.TempDir(), t.TempDir()
	t.Setenv("HOME", home)
	installTUIScenarioFixture(t, home, work, "skill", "---\nallowed-tools: []\ncontext: fork\nagent: general-purpose\n---\n"+scenarioAuthorityMarker)
	startup, err := newTUIStartupWithProviderFactory(context.Background(), scenarioChildConfig(work),
		tui.Interactions{Permissions: allowMCPPort{}, Questions: cancelQuestionPort{}, PlanReview: cancelPlanPort{}},
		func(llmconfig.ResolvedConfig) (provider.LLMProvider, error) { return &targetTUIProvider{}, nil }, nil)
	if err != nil {
		t.Fatal(err)
	}
	result, err := startup.Application.(app.ScenarioApplication).InvokeScenario(context.Background(), app.ScenarioCommand{EntryID: "fixture:run", Arguments: json.RawMessage(`[]`)}, nil)
	closeErr := startup.Close(context.Background())
	if err != nil || closeErr != nil || result.Status != "succeeded" || len(result.Runs) != 1 {
		t.Fatalf("fork result=%+v err=%v close=%v", result, err, closeErr)
	}
	assertScenarioChildHistoryUntrusted(t, home, work, result.Runs[0].Run.SessionID, permission.Evidence{})
}

/* TestEmbeddedForkScenarioPersistsUntrustedChildTask covers the public scenario API and later TUI continuation. */
func TestEmbeddedForkScenarioPersistsUntrustedChildTask(t *testing.T) {
	home, work := t.TempDir(), t.TempDir()
	t.Setenv("HOME", home)
	installTUIScenarioFixture(t, home, work, "skill", "---\nallowed-tools: []\ncontext: fork\nagent: general-purpose\n---\n"+scenarioAuthorityMarker)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"choices":[{"index":0,"message":{"role":"assistant","content":"done"},"finish_reason":"stop"}]}`)
	}))
	defer server.Close()
	cfg := agent.Config{WorkDir: work, UserHome: home, DefaultModel: "fixture",
		Models: []agent.ModelDefinition{{ID: "fixture", Provider: agent.ProviderOpenAI, Model: "fixture", BaseURL: server.URL, Auth: agent.AuthNone}},
		PermissionResponder: agent.PermissionResponderFunc(func(context.Context, agent.PermissionRequest) (agent.PermissionResponse, error) {
			return agent.PermissionResponse{Decision: agent.PermissionAllowOnce}, nil
		}),
	}
	host, err := fox.New(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	s, err := host.CreateSession(context.Background(), agent.SessionOptions{})
	if err != nil {
		t.Fatal(err)
	}
	result, err := s.InvokeScenario(context.Background(), agent.ScenarioRequest{EntryID: "fixture:run", Arguments: json.RawMessage(`[]`)}, nil)
	closeErr := host.Close(context.Background())
	if err != nil || closeErr != nil || result.Status != "succeeded" || len(result.Runs) != 1 {
		t.Fatalf("scenario=%+v err=%v close=%v", result, err, closeErr)
	}
	assertScenarioChildHistoryUntrusted(t, home, work, result.Runs[0].SessionID, permission.Evidence{})
}

/* scenarioDelegationProvider emits one delegate_task in the parent scenario stage, then completes both runs. */
type scenarioDelegationProvider struct{}

/* Generate distinguishes parent execution by the advertised delegation capability and completed tool-call identity. */
func (*scenarioDelegationProvider) Generate(_ context.Context, messages []schema.Message, definitions []schema.ToolDefinition) (*provider.GenerateResponse, error) {
	parent, completed := false, false
	for _, d := range definitions {
		if d.Name == "delegate_task" {
			parent = true
		}
	}
	for _, m := range messages {
		if m.ToolCallID == "scenario-delegate" {
			completed = true
		}
	}
	if parent && !completed {
		args, err := json.Marshal(map[string]any{"task": scenarioAuthorityMarker, "read_only": false})
		if err != nil {
			return nil, err
		}
		return &provider.GenerateResponse{Message: &schema.Message{Role: schema.RoleAssistant, ToolCalls: []schema.ToolCall{{ID: "scenario-delegate", Name: "delegate_task", Arguments: args}}}}, nil
	}
	return &provider.GenerateResponse{Message: &schema.Message{Role: schema.RoleAssistant, Content: "done"}}, nil
}

/* GenerateWithOptions preserves the same deterministic request semantics for optional provider settings. */
func (p *scenarioDelegationProvider) GenerateWithOptions(ctx context.Context, m []schema.Message, d []schema.ToolDefinition, _ provider.GenerateOptions) (*provider.GenerateResponse, error) {
	return p.Generate(ctx, m, d)
}

/* scenarioChildCapture records the actual child identity after the synchronous adapter completes. */
type scenarioChildCapture struct {
	subagent.Runner
	childID *string
}

/* Run delegates to the production runner and retains its durable child-session identity. */
func (r scenarioChildCapture) Run(ctx context.Context, req subagent.Request) (*subagent.Result, error) {
	value, err := r.Runner.Run(ctx, req)
	if value != nil {
		*r.childID = value.SessionID
	}
	return value, err
}

/* TestWorkerScenarioDelegationPersistsUntrustedChildTask covers worker Core.Run followed by model delegation and later direct-user continuation. */
func TestWorkerScenarioDelegationPersistsUntrustedChildTask(t *testing.T) {
	home, work := t.TempDir(), t.TempDir()
	t.Setenv("HOME", home)
	var output bytes.Buffer
	if err := runPackage(context.Background(), home, work, []string{"install", "--scope", "project", "--path", scenarioAuthorityWorker(t)}, &output); err != nil {
		t.Fatal(err)
	}
	var childID string
	cfg := scenarioChildConfig(work)
	cfg.NewChildRunner = func(c childruntime.Config) subagent.Runner {
		return scenarioChildCapture{Runner: newChildRunner(c), childID: &childID}
	}
	startup, err := newTUIStartupWithProviderFactory(context.Background(), cfg,
		tui.Interactions{Permissions: allowMCPPort{}, Questions: cancelQuestionPort{}, PlanReview: cancelPlanPort{}},
		func(llmconfig.ResolvedConfig) (provider.LLMProvider, error) {
			return &scenarioDelegationProvider{}, nil
		}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := startup.Application.Run(context.Background(), app.RunCommand{Prompt: "DIRECT_USER_MARKER inspect only", AllowedTools: []string{}}, nil); err != nil {
		t.Fatal(err)
	}
	result, err := startup.Application.(app.ScenarioApplication).InvokeScenario(context.Background(), app.ScenarioCommand{EntryID: "fixture:run", Arguments: json.RawMessage(`{}`)}, nil)
	parentID := startup.Application.State().Session.ID
	closeErr := startup.Close(context.Background())
	if err != nil || closeErr != nil || result.Status != "succeeded" || childID == "" {
		t.Fatalf("result=%+v child=%s err=%v close=%v", result, childID, err, closeErr)
	}
	parent, err := session.NewFileStoreWithHome(work, home).Open(session.ID(parentID))
	if err != nil {
		t.Fatal(err)
	}
	c := &tuiRuntimeComposition{workDir: work}
	evidence := c.permissionEvidence(parent, foxruntime.RunSnapshot{})(permission.Request{})
	if strings.Contains(evidence.Trusted, scenarioAuthorityMarker) || !strings.Contains(evidence.Trusted, "DIRECT_USER_MARKER") {
		t.Fatalf("parent labels=%+v", evidence)
	}
	assertScenarioChildHistoryUntrusted(t, home, work, childID, evidence)
}
