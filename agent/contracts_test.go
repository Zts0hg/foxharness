package agent_test

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/Zts0hg/foxharness/agent"
)

/* hostContract freezes the host methods visible to an external consumer. */
type hostContract interface {
	CreateSession(context.Context, agent.SessionOptions) (agent.Session, error)
	OpenSession(context.Context, string, agent.SessionOptions) (agent.Session, error)
	Catalog() agent.Catalog
	Close(context.Context) error
}

/* sessionContract freezes the session methods visible to an external consumer. */
type sessionContract interface {
	Info() agent.SessionInfo
	Run(context.Context, agent.RunRequest, agent.Observer) (agent.RunResult, error)
	InvokeScenario(context.Context, agent.ScenarioRequest, agent.Observer) (agent.ScenarioResult, error)
	Cancel()
	Close(context.Context) error
}

var (
	_ hostContract    = (agent.Host)(nil)
	_ agent.Host      = (hostContract)(nil)
	_ sessionContract = (agent.Session)(nil)
	_ agent.Session   = (sessionContract)(nil)
)

/* TestPublicContractsCanBeUsedByAnOutsidePackage checks owned public values and callbacks. */
func TestPublicContractsCanBeUsedByAnOutsidePackage(t *testing.T) {
	ctx := context.Background()
	turns, timeout := 3, time.Minute
	request := agent.RunRequest{
		Prompt: "inspect", DisplayPrompt: "Inspect the fixture",
		Options: agent.RunOptions{Model: "local", Effort: "low", AllowedTools: []string{"echo"}, MaxTurns: &turns, Timeout: &timeout},
	}
	options := agent.SessionOptions{Defaults: request.Options}
	if options.Defaults.Model != "local" || *options.Defaults.Timeout != time.Minute {
		t.Fatal("public session defaults lost the selected run options")
	}
	var observed agent.Event
	var observer agent.Observer = agent.ObserverFunc(func(_ context.Context, event agent.Event) { observed = event })
	observer.Observe(ctx, agent.Event{Kind: agent.EventToolCall, SessionID: "session", RunID: "run", Sequence: 7, CallID: "call", Name: "echo"})
	if observed.RunID != "run" || observed.Sequence != 7 || observed.CallID != "call" {
		t.Fatalf("observer lost execution correlation: %+v", observed)
	}
	tool := agent.ToolRegistration{
		Definition: agent.ToolDefinition{Name: "echo", Description: "Echo JSON", InputSchema: json.RawMessage(`{"type":"object"}`)},
		Execute: func(_ context.Context, call agent.ToolCall) (agent.ToolResult, error) {
			return agent.ToolResult{Text: call.Name, Structured: call.Arguments}, nil
		},
	}
	result, err := tool.Execute(ctx, agent.ToolCall{SessionID: "session", RunID: "run", CallID: "call", Name: "echo", Arguments: json.RawMessage(`{"value":1}`)})
	if err != nil || result.Text != "echo" || string(result.Structured) != `{"value":1}` || tool.ReadOnly || tool.ParallelSafe {
		t.Fatalf("public tool contract/default trust classification: %+v, %v", result, err)
	}
	responder := agent.PermissionResponderFunc(func(_ context.Context, request agent.PermissionRequest) (agent.PermissionResponse, error) {
		if request.ToolName != "echo" {
			t.Fatal("permission request lost tool identity")
		}
		return agent.PermissionResponse{Decision: agent.PermissionAllowOnce}, nil
	})
	response, err := responder.Respond(ctx, agent.PermissionRequest{SessionID: "session", RunID: "run", CallID: "call", ToolName: "echo"})
	if err != nil || response.Decision != agent.PermissionAllowOnce {
		t.Fatalf("public approval callback: %+v, %v", response, err)
	}
	catalog := agent.Catalog{
		Packages: []agent.PackageInfo{{Name: "sample", Version: "1.0.0", Scope: agent.ScopeProject, Generation: "sha", Status: agent.PackageEnabled, Source: agent.PackageSource{Kind: agent.SourceGit, URL: "file:///fixture", RequestedRevision: "v1", ResolvedRevision: "commit"}}},
		Entries:  []agent.EntryInfo{{ID: "sample:echo", Package: "sample", Name: "echo", Kind: agent.EntryWorker, ArgumentsSchema: json.RawMessage(`{"type":"object"}`)}},
		Tools:    []agent.ToolDefinition{tool.Definition},
	}
	if catalog.Entries[0].ID != "sample:echo" || catalog.Tools[0].Name != "echo" || catalog.Packages[0].Source.ResolvedRevision != "commit" {
		t.Fatal("public catalog lost executable identity or fixed source metadata")
	}
}

/* TestRunOptionsJSONPreservesInheritedAndEmptyTools checks distinct capability ceilings. */
func TestRunOptionsJSONPreservesInheritedAndEmptyTools(t *testing.T) {
	tests := []struct {
		name      string
		tools     []string
		wantField string
	}{
		{name: "inherit", tools: nil},
		{name: "deny all", tools: []string{}, wantField: `[]`},
		{name: "narrow", tools: []string{"read_file"}, wantField: `["read_file"]`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			options := agent.RunOptions{AllowedTools: tt.tools}
			data, err := json.Marshal(options)
			if err != nil {
				t.Fatal(err)
			}
			var fields map[string]json.RawMessage
			if err := json.Unmarshal(data, &fields); err != nil {
				t.Fatal(err)
			}
			value, present := fields["allowedTools"]
			if tt.tools == nil && present {
				t.Fatalf("inheritance must omit allowedTools, got %s", data)
			}
			if tt.tools != nil && (!present || string(value) != tt.wantField) {
				t.Fatalf("explicit tools lost field/value: %s", data)
			}
			var roundtrip agent.RunOptions
			if err := json.Unmarshal(data, &roundtrip); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(roundtrip.AllowedTools, tt.tools) {
				t.Fatalf("roundtrip tools = %#v, want %#v", roundtrip.AllowedTools, tt.tools)
			}
			sessionData, err := json.Marshal(agent.SessionOptions{Defaults: options})
			if err != nil {
				t.Fatal(err)
			}
			var session agent.SessionOptions
			if err := json.Unmarshal(sessionData, &session); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(session.Defaults.AllowedTools, tt.tools) {
				t.Fatalf("nested defaults lost explicit selection: %s", sessionData)
			}
			configData, err := json.Marshal(agent.Config{AllowedTools: tt.tools})
			if err != nil {
				t.Fatal(err)
			}
			var config agent.Config
			if err := json.Unmarshal(configData, &config); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(config.AllowedTools, tt.tools) {
				t.Fatalf("host ceiling lost explicit selection: %s", configData)
			}
		})
	}
}

/* TestScenarioArgumentsAndOutcomeEvidenceSurviveJSON checks structured public transport values. */
func TestScenarioArgumentsAndOutcomeEvidenceSurviveJSON(t *testing.T) {
	args := []string{"", "two words", `literal "quotes"`, `back\slash`}
	raw, err := json.Marshal(args)
	if err != nil {
		t.Fatal(err)
	}
	requestData, err := json.Marshal(agent.ScenarioRequest{EntryID: "sample:inspect", Arguments: raw, Options: agent.RunOptions{AllowedTools: []string{}}})
	if err != nil {
		t.Fatal(err)
	}
	var request agent.ScenarioRequest
	if err := json.Unmarshal(requestData, &request); err != nil {
		t.Fatal(err)
	}
	var got []string
	if err := json.Unmarshal(request.Arguments, &got); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, args) || request.Options.AllowedTools == nil {
		t.Fatalf("structured input changed: %s", requestData)
	}

	failure := &agent.Failure{Code: agent.CodeCancelled, Message: "cancelled", Phase: "model", SessionID: "session", RunID: "run", InvocationID: "invocation", Cause: context.Canceled}
	result := agent.ScenarioResult{
		InvocationID: "invocation", EntryID: "sample:inspect", Status: agent.StatusCancelled, Output: json.RawMessage(`{"retained":true}`),
		Runs:     []agent.RunResult{{SessionID: "session", RunID: "run", Status: agent.StatusCancelled, FinishReason: "cancelled", FinalMessage: "partial", CommittedMessage: "committed", TurnCount: 2, Usage: agent.Usage{InputTokens: 11, OutputTokens: 3, CacheCreationTokens: 2, CacheReadTokens: 1}, Partial: true, ErrorKind: "cancelled", Failure: failure, Artifacts: []agent.Artifact{{Kind: "trace", Path: "trace.json"}}, Warnings: []agent.Warning{{Source: "journal", Operation: "write", Message: "sink unavailable"}}}},
		Warnings: []agent.Warning{{Source: "hook", Phase: "after", Message: "hook failed"}}, Failure: failure,
	}
	data, err := json.Marshal(result)
	if err != nil {
		t.Fatal(err)
	}
	var roundtrip agent.ScenarioResult
	if err := json.Unmarshal(data, &roundtrip); err != nil {
		t.Fatal(err)
	}
	run := roundtrip.Runs[0]
	if roundtrip.Status != agent.StatusCancelled || run.SessionID != "session" || run.RunID != "run" || !run.Partial || run.FinishReason != "cancelled" || run.CommittedMessage != "committed" || run.Usage.InputTokens != 11 || run.Artifacts[0].Path != "trace.json" || run.Warnings[0].Message != "sink unavailable" || roundtrip.Warnings[0].Phase != "after" || run.Failure.Code != agent.CodeCancelled {
		t.Fatalf("JSON erased known execution evidence: %s", data)
	}
	beforeRun := agent.ScenarioResult{EntryID: "sample:inspect", Status: agent.StatusFailed, Warnings: result.Warnings, Failure: &agent.Failure{Code: agent.CodeInvalidArguments, Message: "bad arguments"}}
	beforeData, err := json.Marshal(beforeRun)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(beforeData), "hook failed") || beforeRun.Runs != nil {
		t.Fatalf("invocation warning depends on an invented run: %s", beforeData)
	}
}

/* TestConfigJSONOmitsCredentialsAndHostCapabilities checks process-local capability boundaries. */
func TestConfigJSONOmitsCredentialsAndHostCapabilities(t *testing.T) {
	config := agent.Config{
		WorkDir: "/workspace", ProjectRoot: "/project", UserHome: "/home/fixture", DefaultModel: "local",
		Models: []agent.ModelDefinition{{ID: "local", Provider: agent.ProviderOpenAI, Model: "remote-model", Auth: agent.AuthNone, BaseURL: "http://127.0.0.1/v1", APIKey: "credential-never-on-wire"}},
		Tools:  []agent.ToolRegistration{{Definition: agent.ToolDefinition{Name: "echo"}, ReadOnly: true, ParallelSafe: true, Execute: func(context.Context, agent.ToolCall) (agent.ToolResult, error) { return agent.ToolResult{}, nil }}},
		PermissionResponder: agent.PermissionResponderFunc(func(context.Context, agent.PermissionRequest) (agent.PermissionResponse, error) {
			return agent.PermissionResponse{Decision: agent.PermissionDeny}, nil
		}),
	}
	data, err := json.Marshal(config)
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "credential-never-on-wire") || fields["tools"] != nil || fields["permissionResponder"] != nil {
		t.Fatalf("host-only capability leaked: %s", data)
	}
	var decoded agent.Config
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.Models[0].ID != "local" || decoded.Models[0].Provider != agent.ProviderOpenAI || decoded.Models[0].Model != "remote-model" || decoded.Models[0].Auth != agent.AuthNone || decoded.Models[0].APIKey != "" || decoded.Tools != nil || decoded.PermissionResponder != nil {
		t.Fatalf("public configuration roundtrip: %+v", decoded)
	}
}

/* TestFailureRetainsTypedCauseWithoutSerializingIt checks local errors and safe wire diagnostics. */
func TestFailureRetainsTypedCauseWithoutSerializingIt(t *testing.T) {
	failure := &agent.Failure{Code: agent.CodeCancelled, Message: "execution cancelled", RunID: "known-run", Cause: context.Canceled}
	var err error = failure
	if !errors.Is(err, context.Canceled) {
		t.Fatal("cancellation cause was not unwrapped")
	}
	var typed *agent.Failure
	if !errors.As(err, &typed) || typed.Code != agent.CodeCancelled || typed.RunID != "known-run" {
		t.Fatal("typed failure lost code or correlation")
	}
	if err.Error() != "execution cancelled" {
		t.Fatalf("error description = %q", err.Error())
	}
	data, marshalErr := json.Marshal(failure)
	if marshalErr != nil {
		t.Fatal(marshalErr)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		t.Fatal(err)
	}
	if _, ok := fields["cause"]; ok {
		t.Fatalf("process-local cause serialized: %s", data)
	}
	var roundtrip agent.Failure
	if err := json.Unmarshal(data, &roundtrip); err != nil {
		t.Fatal(err)
	}
	if roundtrip.Cause != nil || roundtrip.Code != agent.CodeCancelled || roundtrip.RunID != "known-run" {
		t.Fatalf("wire failure contract changed: %s", data)
	}
}
