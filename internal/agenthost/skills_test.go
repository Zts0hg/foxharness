package agenthost

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/Zts0hg/foxharness/agent"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

/* TestEmbeddedPackageSkillsAndLegacyConflictUseStartupCatalog exercises the real composition. */
func TestEmbeddedPackageSkillsAndLegacyConflictUseStartupCatalog(t *testing.T) {
	config := embeddedConfig(t, "http://127.0.0.1:1")
	installSkillFixture(t, config, "---\ndescription: auxiliary\n---\nfixed content")
	h, err := newHost(context.Background(), config)
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close(context.Background())
	s, err := h.CreateSession(context.Background(), agent.SessionOptions{})
	if err != nil {
		t.Fatal(err)
	}
	registry := s.(*embeddedSession).core.Services().(*sessionResources).skills
	if skill, ok := registry.Lookup("guide"); !ok || skill.Content != "fixed content" {
		t.Fatal("embedded auxiliary skill missing")
	}
	dir := filepath.Join(config.WorkDir, ".foxharness", "skills", "legacy")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("---\naliases: [guide:explain]\n---\nlegacy"), 0600); err != nil {
		t.Fatal(err)
	}
	fresh, err := newHost(context.Background(), config)
	if err != nil {
		t.Fatal(err)
	}
	defer fresh.Close(context.Background())
	if fresh.Catalog().Packages[0].Status != agent.PackageRejected || len(fresh.Catalog().Entries) != 0 {
		t.Fatal("embedded startup ignored legacy alias conflict")
	}
	if len(h.Catalog().Entries) != 1 {
		t.Fatal("existing catalog changed")
	}
}

/* TestEmbeddedConditionalSkillsActivateAfterSuccessfulFileTools checks the real provider, permission and next-turn paths. */
func TestEmbeddedConditionalSkillsActivateAfterSuccessfulFileTools(t *testing.T) {
	for _, tc := range []struct {
		name, tool, path        string
		missing, hidden, denied bool
		noSkillTool             bool
		active                  bool
	}{
		{name: "read", tool: "read_file", path: "main.go", active: true},
		{name: "read without skill", tool: "read_file", path: "main.go", active: true, noSkillTool: true},
		{name: "write", tool: "write_file", path: "main.go", active: true},
		{name: "edit", tool: "edit_file", path: "main.go", active: true},
		{name: "missing", tool: "read_file", path: "main.go", missing: true},
		{name: "nonmatching", tool: "read_file", path: "notes.txt"},
		{name: "hidden", tool: "read_file", path: "main.go", hidden: true, active: true},
		{name: "denied", tool: "write_file", path: "main.go", denied: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			type observation struct {
				text    string
				results map[string]string
			}
			requests := make(chan observation, 16)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var body struct {
					Messages []struct {
						Role       string
						Content    json.RawMessage
						ToolCallID string `json:"tool_call_id"`
					}
				}
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Error(err)
					http.Error(w, "bad request", http.StatusBadRequest)
					return
				}
				seen := observation{results: map[string]string{}}
				for _, message := range body.Messages {
					seen.text += string(message.Content)
					if message.Role == "tool" {
						seen.results[message.ToolCallID] = string(message.Content)
					}
				}
				select {
				case requests <- seen:
				default:
					t.Error("unexpected extra provider request")
				}
				delta := map[string]any{"role": "assistant", "content": "done"}
				finish := "stop"
				name, id, args := "", "", map[string]any{}
				if _, ok := seen.results["conditional-file"]; !ok {
					name, id = tc.tool, "conditional-file"
					args = map[string]any{"path": tc.path, "content": "package changed", "old_string": "original", "new_string": "changed"}
				} else if _, ok := seen.results["conditional-skill"]; !ok && !tc.noSkillTool {
					name, id, args = "skill", "conditional-skill", map[string]any{"name": "guide"}
				}
				if name != "" {
					raw, _ := json.Marshal(args)
					delta = map[string]any{"tool_calls": []any{map[string]any{"index": 0, "id": id, "type": "function", "function": map[string]any{"name": name, "arguments": string(raw)}}}}
					finish = "tool_calls"
				}
				raw, err := json.Marshal(map[string]any{"choices": []any{map[string]any{"index": 0, "delta": delta, "finish_reason": finish}}})
				if err != nil {
					t.Error(err)
					return
				}
				w.Header().Set("Content-Type", "text/event-stream")
				fmt.Fprintf(w, "data: %s\n\ndata: [DONE]\n\n", raw)
			}))
			defer server.Close()
			config := embeddedConfig(t, server.URL)
			config.AllowedTools = []string{tc.tool, "skill"}
			if tc.noSkillTool {
				config.AllowedTools = []string{tc.tool}
			}
			filePath := filepath.Join(config.WorkDir, tc.path)
			if tc.denied {
				filePath = filepath.Join(t.TempDir(), "main.go")
				tc.path = filePath
			}
			approvals := make(chan agent.PermissionRequest, 8)
			config.PermissionResponder = agent.PermissionResponderFunc(func(_ context.Context, request agent.PermissionRequest) (agent.PermissionResponse, error) {
				approvals <- request
				decision := agent.PermissionAllowOnce
				if tc.denied && request.ToolName == tc.tool {
					decision = agent.PermissionDeny
				}
				return agent.PermissionResponse{Decision: decision}, nil
			})
			if !tc.missing {
				if err := os.WriteFile(filePath, []byte("package original"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			body := "---\ndescription: conditional fixture\npaths: ['*.go']\n"
			if tc.hidden {
				body += "disable-model-invocation: true\n"
			}
			installSkillFixture(t, config, body+"---\nconditional-package-instructions")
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
			other, err := host.CreateSession(context.Background(), agent.SessionOptions{})
			if err != nil {
				t.Fatal(err)
			}
			defer other.Close(context.Background())
			registry := s.(*embeddedSession).core.Services().(*sessionResources).skills
			if _, ok := registry.Lookup("guide"); ok || !registry.HasConditional() {
				t.Fatal("conditional fixture started active")
			}
			result, err := s.Run(context.Background(), agent.RunRequest{Prompt: "Exercise the file tool and then the guide skill."}, nil)
			if err != nil || result.Status != agent.StatusSucceeded {
				t.Fatalf("run=%+v err=%v", result, err)
			}
			var afterFile, afterSkill observation
			for len(requests) > 0 {
				seen := <-requests
				if _, ok := seen.results["conditional-file"]; ok {
					if _, done := seen.results["conditional-skill"]; done {
						afterSkill = seen
					} else {
						afterFile = seen
					}
				}
			}
			if afterFile.results["conditional-file"] == "" || (!tc.noSkillTool && afterSkill.results["conditional-skill"] == "") {
				t.Fatal("actual tool results were not observed")
			}
			_, active := registry.Lookup("guide")
			if active != tc.active {
				t.Errorf("active=%v want=%v file result=%s", active, tc.active, afterFile.results["conditional-file"])
			}
			wantReminders := 0
			if tc.active && !tc.hidden && !tc.noSkillTool {
				wantReminders = 1
			}
			const reminder = "A new skill became available for the rest of this session:"
			for label, seen := range map[string]observation{"after file": afterFile, "after skill": afterSkill} {
				if count := strings.Count(seen.text, reminder); count != wantReminders {
					t.Errorf("%s reminders=%d want=%d", label, count, wantReminders)
				}
			}
			skillResult := afterSkill.results["conditional-skill"]
			if tc.noSkillTool {
				if skillResult != "" {
					t.Errorf("unexpected skill invocation: %s", skillResult)
				}
			} else if tc.active && !tc.hidden {
				if !strings.Contains(skillResult, "conditional-package-instructions") {
					t.Errorf("skill result=%s", skillResult)
				}
			} else {
				want := "unknown skill"
				if tc.hidden {
					want = "not model-invocable"
				}
				if !strings.Contains(skillResult, want) {
					t.Errorf("skill result=%s want=%s", skillResult, want)
				}
			}
			if tc.denied {
				if !strings.Contains(afterFile.results["conditional-file"], "denied") {
					t.Error("file operation was not denied")
				}
				if len(approvals) == 0 {
					t.Error("denial control did not ask permission")
				}
				raw, err := os.ReadFile(filePath)
				if err != nil || string(raw) != "package original" {
					t.Fatalf("denied file write changed file: %q %v", raw, err)
				}
			}
			otherSkills := other.(*embeddedSession).core.Services().(*sessionResources).skills
			if _, ok := otherSkills.Lookup("guide"); ok || !otherSkills.HasConditional() {
				t.Error("activation leaked into another session")
			}
			explicit, err := s.InvokeScenario(context.Background(), agent.ScenarioRequest{EntryID: "guide:explain", Arguments: json.RawMessage("[]")}, nil)
			if err != nil || explicit.Status != agent.StatusSucceeded {
				t.Fatalf("explicit entry=%+v err=%v", explicit, err)
			}
			for len(requests) > 0 {
				if count := strings.Count((<-requests).text, reminder); count != 0 {
					t.Errorf("later run repeated %d activation reminders", count)
				}
			}
		})
	}
}
