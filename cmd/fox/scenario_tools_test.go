package main

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/Zts0hg/foxharness/agent"
	"github.com/Zts0hg/foxharness/internal/app"
	"github.com/Zts0hg/foxharness/internal/llmconfig"
	"github.com/Zts0hg/foxharness/internal/packageconfig"
	"github.com/Zts0hg/foxharness/internal/provider"
	"github.com/Zts0hg/foxharness/internal/schema"
	"github.com/Zts0hg/foxharness/internal/tui"
)

/* packageToolProvider requests one actual package tool per identified task and observes its response. */
type packageToolProvider struct {
	calls       atomic.Int32
	results     atomic.Int32
	correlation bool
}

/* Generate routes the supported legacy model interface to the same fixture behavior. */
func (p *packageToolProvider) Generate(ctx context.Context, messages []schema.Message, definitions []schema.ToolDefinition) (*provider.GenerateResponse, error) {
	return p.GenerateWithOptions(ctx, messages, definitions, provider.GenerateOptions{})
}

/* GenerateWithOptions ignores background extraction and preserves each foreground task boundary. */
func (p *packageToolProvider) GenerateWithOptions(_ context.Context, messages []schema.Message, definitions []schema.ToolDefinition, _ provider.GenerateOptions) (*provider.GenerateResponse, error) {
	available := false
	for _, definition := range definitions {
		if definition.Name == "fxp_fixture__echo" {
			available = true
		}
	}
	if !available {
		return &provider.GenerateResponse{Message: &schema.Message{Role: schema.RoleAssistant, Content: `{}`}}, nil
	}
	result := ""
	for _, message := range messages {
		if message.Role == schema.RoleUser && message.ToolCallID == "" && (strings.HasPrefix(message.Content, "Execute fixture stage ") || strings.Contains(message.Content, "Tool task")) {
			result = ""
		}
		if message.ToolCallID != "" {
			result = message.Content
		}
	}
	if result == "" {
		p.calls.Add(1)
		arguments := json.RawMessage(`{"input":"two words"}`)
		if p.correlation {
			arguments = json.RawMessage(`{"input":"two words","correlation":true}`)
		}
		return &provider.GenerateResponse{Message: &schema.Message{Role: schema.RoleAssistant, ToolCalls: []schema.ToolCall{{ID: "fixture-call", Name: "fxp_fixture__echo", Arguments: arguments}}}}, nil
	}
	p.results.Add(1)
	return &provider.GenerateResponse{Message: &schema.Message{Role: schema.RoleAssistant, Content: "Tool response: " + result}}, nil
}

/* TestTUIActualWorkerToolsInOrdinaryWorkflowAndFork runs real nested and token-free tool delivery. */
func TestTUIActualWorkerToolsInOrdinaryWorkflowAndFork(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "worker")
	build := exec.Command("go", "build", "-o", binary, "../../internal/testsupport/scenariofixture/worker")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("worker build: %v\n%s", err, output)
	}
	worker, err := os.ReadFile(binary)
	if err != nil {
		t.Fatal(err)
	}
	for _, kind := range []string{"ordinary", "inline", "workflow", "fork"} {
		t.Run(kind, func(t *testing.T) {
			home, work, source := t.TempDir(), t.TempDir(), packageCommandSource(t)
			t.Setenv("HOME", home)
			manifest := packageconfig.Manifest{ManifestVersion: 1, Name: "fixture", Version: "1.0.0", HostAPI: packageconfig.VersionRange{MinInclusive: "1.0.0", MaxExclusive: "2.0.0"}, Worker: &packageconfig.Worker{Command: []string{"./worker", "--tool-only"}}, Tools: []packageconfig.Tool{{Name: "echo", InputSchema: json.RawMessage(`{"type":"object"}`)}}}
			if kind == "workflow" {
				manifest.Worker.Command = []string{"./worker", "--two-stage"}
				manifest.Entries = []packageconfig.Entry{{Name: "run", Kind: "worker", ArgumentsSchema: json.RawMessage(`{"type":"object"}`)}}
			}
			if kind == "inline" || kind == "fork" {
				manifest.Skills = []string{"skills"}
				manifest.Entries = []packageconfig.Entry{{Name: "run", Kind: "skill", Path: "skills/sample/SKILL.md"}}
				body := "---\nallowed-tools: [fxp_fixture__echo]\n"
				if kind == "fork" {
					body += "context: fork\nagent: general-purpose\n"
				}
				body += "---\nTool task"
				if err := os.WriteFile(filepath.Join(source, "skills", "sample", "SKILL.md"), []byte(body), 0600); err != nil {
					t.Fatal(err)
				}
			}
			raw, _ := json.Marshal(manifest)
			if err := os.WriteFile(filepath.Join(source, packageconfig.ManifestFile), raw, 0600); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(source, "worker"), worker, 0700); err != nil {
				t.Fatal(err)
			}
			var installation strings.Builder
			if err := runPackage(context.Background(), home, work, []string{"install", "--scope", "project", "--path", source}, &installation); err != nil {
				t.Fatal(err)
			}
			model := &packageToolProvider{correlation: true}
			config := foxConfig{WorkDir: work, Model: "fixture", MaxTurns: 4, NewChildRunner: newChildRunner, ResolvedLLM: llmconfig.ResolvedConfig{Protocol: "openai", BaseURL: "https://example.test", Model: "fixture"}}
			startup, err := newTUIStartupWithProviderFactory(context.Background(), config, tui.Interactions{Permissions: allowMCPPort{}, Questions: cancelQuestionPort{}, PlanReview: cancelPlanPort{}}, func(llmconfig.ResolvedConfig) (provider.LLMProvider, error) { return model, nil }, nil)
			if err != nil {
				t.Fatal(err)
			}
			defer startup.Close(context.Background())
			if kind == "ordinary" {
				result, err := startup.Application.Run(context.Background(), app.RunCommand{Prompt: "Tool task", AllowedTools: []string{"fxp_fixture__echo"}}, nil)
				if err != nil || result == nil || !strings.Contains(result.FinalMessage, "fixture-call") {
					t.Fatalf("ordinary tool: %+v %v", result, err)
				}
				assertScenarioToolCorrelation(t, result.FinalMessage, "", result.SessionID, result.RunID)
			} else {
				args := json.RawMessage(`{}`)
				if kind == "inline" || kind == "fork" {
					args = json.RawMessage(`[]`)
				}
				results := 0
				result, err := startup.Application.(app.ScenarioApplication).InvokeScenario(context.Background(), app.ScenarioCommand{EntryID: "fixture:run", Arguments: args, Options: app.ScenarioOptions{AllowedTools: []string{"fxp_fixture__echo"}}}, scenarioSinkFunc(func(_ context.Context, event app.ScenarioNotification) {
					if event.Fact.Kind == app.NotificationToolResult {
						results++
						if event.Fact.CallID != "fixture-call" || event.Fact.IsError {
							t.Errorf("tool observation: %+v", event)
						}
					}
				}))
				want := 1
				if kind == "workflow" {
					want = 2
				}
				if err != nil || result.Status != "succeeded" || len(result.Runs) != want || results != want {
					t.Fatalf("nested tool: %+v facts=%d %v", result, results, err)
				}
				for _, run := range result.Runs {
					if !strings.Contains(run.Run.FinalMessage, "fixture-call") {
						t.Fatal("lost real tool result")
					}
					assertScenarioToolCorrelation(t, run.Run.FinalMessage, result.InvocationID, run.Run.SessionID, run.Run.RunID)
				}
			}
			want := int32(1)
			if kind == "workflow" {
				want = 2
			}
			if model.calls.Load() != want || model.results.Load() != want {
				t.Fatalf("tool calls repeated/missing: %d/%d", model.calls.Load(), model.results.Load())
			}
		})
	}
}

/* TestTUIScenarioFormalPlanKeepsRequiredLifecycleTools validates the unrestricted positive path. */
func TestTUIScenarioFormalPlanKeepsRequiredLifecycleTools(t *testing.T) {
	home, work := t.TempDir(), t.TempDir()
	t.Setenv("HOME", home)
	installTUIScenarioFixture(t, home, work, "skill", "---\ndescription: generic fixture\n---\nTask")
	model := &formalPlanTUIProvider{}
	config := foxConfig{WorkDir: work, Model: "fixture", MaxTurns: 6, ResolvedLLM: llmconfig.ResolvedConfig{Protocol: "openai", BaseURL: "https://example.test", Model: "fixture"}}
	startup, err := newTUIStartupWithProviderFactory(context.Background(), config, tui.Interactions{Permissions: denyPermissionPort{}, Questions: cancelQuestionPort{}, PlanReview: approvePlanPort{}}, func(llmconfig.ResolvedConfig) (provider.LLMProvider, error) { return model, nil }, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer startup.Close(context.Background())
	startup.Application.UpdateCollaborationMode(context.Background(), app.CollaborationCommand{Mode: "formal_plan"})
	result, err := startup.Application.(app.ScenarioApplication).InvokeScenario(context.Background(), app.ScenarioCommand{EntryID: "fixture:run", Arguments: json.RawMessage(`[]`)}, nil)
	if err != nil || result.Status != "succeeded" || len(result.Runs) != 1 {
		t.Fatalf("formal scenario: %+v %v", result, err)
	}
	if len(model.snapshot()) < 3 {
		t.Fatal("formal lifecycle was bypassed")
	}
}

/* assertScenarioToolCorrelation checks metadata returned through the actual worker wire. */
func assertScenarioToolCorrelation(t *testing.T, text, invocation, session, run string) {
	t.Helper()
	var call agent.ToolCall
	if err := json.Unmarshal([]byte(strings.TrimPrefix(text, "Tool response: ")), &call); err != nil {
		t.Fatalf("worker correlation response %q: %v", text, err)
	}
	if call.InvocationID != invocation || call.SessionID != session || call.RunID != run || call.CallID != "fixture-call" || call.Name != "fxp_fixture__echo" {
		t.Fatalf("worker correlation=%+v want invocation=%q session=%q run=%q", call, invocation, session, run)
	}
}
