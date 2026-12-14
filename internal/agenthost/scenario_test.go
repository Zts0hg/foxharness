package agenthost

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Zts0hg/foxharness/agent"
	"github.com/Zts0hg/foxharness/internal/packageconfig"
	"github.com/Zts0hg/foxharness/internal/packageinstall"
	"github.com/Zts0hg/foxharness/internal/session"
	"github.com/Zts0hg/foxharness/internal/slash"
)

/* installSkillFixture installs a declared generic skill without publishing other files as entries. */
func installSkillFixture(t *testing.T, config agent.Config, body string) {
	t.Helper()
	source := t.TempDir()
	path := filepath.Join(source, "skills", "guide", "SKILL.md")
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
	manifest := packageconfig.Manifest{ManifestVersion: 1, Name: "guide", Version: "1.0.0", HostAPI: packageconfig.VersionRange{MinInclusive: "1.0.0", MaxExclusive: "2.0.0"}, Skills: []string{"skills"}, Entries: []packageconfig.Entry{{Name: "explain", Kind: "skill", Path: "skills/guide/SKILL.md"}}}
	raw, err := json.Marshal(manifest)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(source, packageconfig.ManifestFile), raw, 0600); err != nil {
		t.Fatal(err)
	}
	stores, err := packageconfig.OpenStores(config.UserHome, config.WorkDir)
	if err != nil {
		t.Fatal(err)
	}
	defer stores.Close()
	manager := packageinstall.Manager{Stores: stores}
	if _, err := manager.Install(context.Background(), agent.ScopeProject, agent.PackageSource{Kind: agent.SourceLocal, Path: source}); err != nil {
		t.Fatal(err)
	}
}

/* TestEmbeddedForkGrantIncludesSkillArguments distinguishes exact replay from a different delegated task. */
func TestEmbeddedForkGrantIncludesSkillArguments(t *testing.T) {
	config := embeddedConfig(t, modelEndpoint(t, "fork", make(chan modelObservation, 20)).URL)
	installSkillFixture(t, config, "---\ncontext: fork\nagent: general-purpose\n---\nInspect [$0][$1]")
	var approvals []agent.PermissionRequest
	config.PermissionResponder = agent.PermissionResponderFunc(func(_ context.Context, request agent.PermissionRequest) (agent.PermissionResponse, error) {
		approvals = append(approvals, request)
		if len(approvals) == 1 {
			return agent.PermissionResponse{Decision: agent.PermissionAllowSession}, nil
		}
		return agent.PermissionResponse{Decision: agent.PermissionDeny}, nil
	})
	host, err := newHost(t.Context(), config)
	if err != nil {
		t.Fatal(err)
	}
	defer host.Close(t.Context())
	session, err := host.CreateSession(t.Context(), agent.SessionOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close(t.Context())
	for index, args := range []string{`["item one",""]`, `[ "item one", "" ]`, `["item","one"]`} {
		result, err := session.InvokeScenario(t.Context(), agent.ScenarioRequest{EntryID: "guide:explain", Arguments: json.RawMessage(args)}, nil)
		if index < 2 && (err != nil || len(result.Runs) != 1) {
			t.Fatalf("approved fork %d: %+v %v", index, result, err)
		}
		if index == 2 && (err == nil || len(result.Runs) != 0 || result.Failure == nil || result.Failure.Code != agent.CodePermissionDenied) {
			t.Errorf("changed arguments escaped approval, runs=%d err=%v", len(result.Runs), err)
		}
	}
	if len(approvals) != 2 || !strings.Contains(string(approvals[0].Arguments), `["item one",""]`) || !strings.Contains(string(approvals[1].Arguments), `["item","one"]`) {
		t.Fatalf("fork approvals=%+v", approvals)
	}
}

/* TestPublicScenarioRunsInlineForkAndWorkerThroughBoundCore covers actual outcomes and ordered boundaries. */
func TestPublicScenarioRunsInlineForkAndWorkerThroughBoundCore(t *testing.T) {
	for _, kind := range []string{"inline", "fork", "worker"} {
		t.Run(kind, func(t *testing.T) {
			requests := make(chan modelObservation, 20)
			config := embeddedConfig(t, modelEndpoint(t, kind, requests).URL)
			config.PermissionResponder = agent.PermissionResponderFunc(func(context.Context, agent.PermissionRequest) (agent.PermissionResponse, error) {
				return agent.PermissionResponse{Decision: agent.PermissionAllowOnce}, nil
			})
			entry := "guide:explain"
			arguments := json.RawMessage(`["", "a b", "literal\"quote"]`)
			if kind == "worker" {
				installWorkerFixture(t, config, true)
				entry = "fixture:run"
				arguments = json.RawMessage(`{}`)
			} else {
				body := "---\ndescription: generic fixture\n"
				if kind == "fork" {
					body += "context: fork\nagent: general-purpose\n"
				}
				body += "---\nExact arguments [$0][$1][$2]"
				installSkillFixture(t, config, body)
			}
			host, err := newHost(context.Background(), config)
			if err != nil {
				t.Fatal(err)
			}
			defer host.Close(context.Background())
			s, err := host.CreateSession(context.Background(), agent.SessionOptions{})
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close(context.Background())
			events := []agent.Event{}
			result, err := s.InvokeScenario(context.Background(), agent.ScenarioRequest{EntryID: entry, Arguments: arguments}, agent.ObserverFunc(func(ctx context.Context, event agent.Event) {
				events = append(events, event)
				_, err := s.Run(ctx, agent.RunRequest{Prompt: "reentrant"}, nil)
				if failure, ok := err.(*agent.Failure); !ok || failure.Code != agent.CodeSessionBusy {
					t.Errorf("scenario callback reentry=%v", err)
				}
			}))
			if err != nil || result.Status != agent.StatusSucceeded || result.InvocationID == "" || result.EntryID != entry {
				t.Fatalf("scenario=%#v/%v", result, err)
			}
			count := 1
			if kind == "worker" {
				count = 2
			}
			if len(result.Runs) != count {
				t.Fatalf("runs=%#v", result.Runs)
			}
			for _, run := range result.Runs {
				if run.Status != agent.StatusSucceeded || run.RunID == "" || run.FinalMessage != "complete" {
					t.Fatalf("run=%#v", run)
				}
				if kind == "fork" {
					if run.SessionID == s.Info().ID {
						t.Fatal("fork ran on parent")
					}
				} else if run.SessionID != s.Info().ID {
					t.Fatal("stage lost caller session")
				}
			}
			if events[0].Kind != agent.EventInvocationStarted || events[len(events)-1].Kind != agent.EventInvocationCompleted {
				t.Fatalf("boundaries=%#v", events)
			}
			for i, event := range events {
				if event.Sequence != uint64(i+1) || event.InvocationID != result.InvocationID || event.EntryID != entry {
					t.Fatalf("correlation=%#v", event)
				}
			}
			if kind == "inline" {
				request := <-requests
				if !strings.Contains(request.prompt, `Exact arguments [][a b][literal"quote]`) {
					t.Fatalf("structured arguments=%q", request.prompt)
				}
			}
		})
	}
}

/* TestPublicRunIsolatesScenarioCallbackContext reuses a stage observer's context in a second session. */
func TestPublicRunIsolatesScenarioCallbackContext(t *testing.T) {
	type traceKey struct{}
	config := embeddedConfig(t, toolEndpoint(t, "probe", make(chan toolRequest, 8)).URL)
	installSkillFixture(t, config, "---\ndescription: fixture\n---\nScenario task")
	config.AllowedTools = []string{"probe"}
	config.PermissionResponder = agent.PermissionResponderFunc(func(context.Context, agent.PermissionRequest) (agent.PermissionResponse, error) {
		return agent.PermissionResponse{Decision: agent.PermissionAllowOnce}, nil
	})
	var calls []agent.ToolCall
	deadline := time.Now().Add(10 * time.Second)
	config.Tools = []agent.ToolRegistration{{
		Definition: agent.ToolDefinition{Name: "probe", InputSchema: json.RawMessage(`{"type":"object"}`)},
		Execute: func(ctx context.Context, call agent.ToolCall) (agent.ToolResult, error) {
			calls = append(calls, call)
			if len(calls) == 1 {
				if ctx.Value(traceKey{}) != "direct" {
					t.Error("lost application context value")
				}
				if got, ok := ctx.Deadline(); !ok || !got.Equal(deadline) {
					t.Errorf("caller deadline changed: %v", got)
				}
				_ = slash.ExecuteHooks(ctx, &slash.FrontmatterHooks{Before: "exit 7"}, config.WorkDir, time.Second)
			}
			return agent.ToolResult{Text: "ok"}, nil
		},
	}}
	h, err := newHost(t.Context(), config)
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close(t.Context())
	source, err := h.CreateSession(t.Context(), agent.SessionOptions{})
	if err != nil {
		t.Fatal(err)
	}
	target, err := h.CreateSession(t.Context(), agent.SessionOptions{})
	if err != nil {
		t.Fatal(err)
	}
	result, err := source.InvokeScenario(t.Context(), agent.ScenarioRequest{EntryID: "guide:explain", Arguments: json.RawMessage(`[]`)}, agent.ObserverFunc(func(ctx context.Context, event agent.Event) {
		if event.Kind != agent.EventStageStarted {
			return
		}
		direct, cancel := context.WithDeadline(context.WithoutCancel(ctx), deadline)
		defer cancel()
		if _, err := target.Run(context.WithValue(direct, traceKey{}, "direct"), agent.RunRequest{Prompt: "direct input"}, nil); err != nil {
			t.Errorf("direct run failed: %v", err)
		}
	}))
	if err != nil {
		t.Fatal(err)
	}
	if len(calls) != 2 || calls[0].SessionID != target.Info().ID || calls[0].InvocationID != "" || calls[1].InvocationID != result.InvocationID {
		t.Errorf("tool attribution crossed sessions: %+v", calls)
	}
	if len(result.Warnings) != 0 {
		t.Errorf("scenario received another run's hook failure: %+v", result.Warnings)
	}
	for _, s := range []agent.Session{source, target} {
		records, err := session.NewMessageLog(&session.StoredSession{RootDir: s.Info().Directory}).LoadRecords()
		if err != nil || len(records) == 0 {
			t.Fatalf("read persisted input: %v", err)
		}
		if records[0].Message.Untrusted != (s == source) {
			t.Errorf("incorrect input provenance: %+v", records[0].Message)
		}
	}
}

/* TestPublicScenarioRejectsPreparationWithoutRequiredApproval prevents shell side effects before core admission. */
func TestPublicScenarioRejectsPreparationWithoutRequiredApproval(t *testing.T) {
	requests := make(chan modelObservation, 8)
	config := embeddedConfig(t, modelEndpoint(t, "never", requests).URL)
	installSkillFixture(t, config, "---\nhooks:\n  before: touch forbidden-marker\n---\nfixture task")
	host, err := newHost(context.Background(), config)
	if err != nil {
		t.Fatal(err)
	}
	defer host.Close(context.Background())
	s, err := host.CreateSession(context.Background(), agent.SessionOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close(context.Background())
	result, err := s.InvokeScenario(context.Background(), agent.ScenarioRequest{EntryID: "guide:explain", Arguments: json.RawMessage(`[]`)}, nil)
	requireFailure(t, err, agent.CodePermissionDenied)
	if len(result.Runs) != 0 || result.Status != agent.StatusFailed {
		t.Fatalf("unexpected execution=%#v", result)
	}
	if _, err := os.Stat(filepath.Join(config.WorkDir, "forbidden-marker")); !os.IsNotExist(err) {
		t.Fatal("denied hook executed")
	}
	select {
	case request := <-requests:
		t.Fatalf("denied preparation reached model: %#v", request)
	default:
	}
}
