package permission

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/Zts0hg/foxharness/internal/schema"
	"github.com/Zts0hg/foxharness/internal/toolpolicy"
	"github.com/Zts0hg/foxharness/internal/tools"
)

func TestCoordinatorRoutesAskModeToUserAndStoresSessionGrant(t *testing.T) {
	state := NewState(ModeAsk, false)
	approver := &fakeApprover{decision: UserDecision{Kind: UserAllowSession}}
	sink := &fakeStateSink{}
	coordinator := NewCoordinator(Config{
		State: state, Workspace: t.TempDir(), CWD: t.TempDir(), Source: SourceMain, Approver: approver, Sink: sink,
	})
	call := toolCall("bash", map[string]string{"command": "go test ./..."})

	if err := coordinator.Authorize(context.Background(), call); err != nil {
		t.Fatalf("Authorize() error = %v", err)
	}
	if approver.calls != 1 {
		t.Fatalf("approver calls = %d, want 1", approver.calls)
	}
	if sink.stateChanges != 1 {
		t.Fatalf("state changes = %d, want 1", sink.stateChanges)
	}
	if err := coordinator.Authorize(context.Background(), call); err != nil {
		t.Fatalf("Authorize() with grant error = %v", err)
	}
	if approver.calls != 1 {
		t.Fatalf("approver calls after grant = %d, want 1", approver.calls)
	}
}

/* TestSessionGrantPreservesExactJSONNumbers checks both the approval text and the granted object identity. */
func TestSessionGrantPreservesExactJSONNumbers(t *testing.T) {
	approver := &fakeApprover{decision: UserDecision{Kind: UserAllowSession}}
	coordinator := NewCoordinator(Config{Approver: approver})
	call := schema.ToolCall{Name: "host_lookup", Arguments: json.RawMessage(`{"id":9007199254740992,"type":"record"}`)}
	if err := coordinator.Authorize(t.Context(), call); err != nil {
		t.Fatal(err)
	}
	approver.decision.Kind = UserDeny
	call.Arguments = json.RawMessage(`{"type": "record", "id": 9007199254740992}`)
	if err := coordinator.Authorize(t.Context(), call); err != nil || approver.calls != 1 {
		t.Fatalf("equivalent JSON lost its grant: %v", err)
	}
	call.Arguments = json.RawMessage(`{"id":9007199254740993,"type":"record"}`)
	if err := coordinator.Authorize(t.Context(), call); err == nil || approver.calls != 2 {
		t.Errorf("different record reused the grant, calls=%d err=%v", approver.calls, err)
	}
	if got := Classify("", "", SourceMain, call).Request.Arguments; got != string(call.Arguments) {
		t.Errorf("approval displayed a different record: %s", got)
	}
}

/* TestSessionGrantKeepsAmbiguousObjectMembers distinguishes inputs decoded differently by Go struct handlers. */
func TestSessionGrantKeepsAmbiguousObjectMembers(t *testing.T) {
	for _, tc := range []struct{ name, first, next string }{
		{"duplicate", `{"correlation":null}`, `{"correlation":true,"correlation":null}`},
		{"escaped_duplicate", `{"obj":[{"id":null}]}`, `{"obj":[{"id":1,"\u0069d":null}]}`},
		{"case_match", `{"Enabled":false,"enabled":true}`, `{"enabled":true,"Enabled":false}`},
		{"unicode_case_match", `[{"k":1,"K":2}]`, `[{"K":2,"k":1}]`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			approver := &fakeApprover{decision: UserDecision{Kind: UserAllowSession}}
			coordinator := NewCoordinator(Config{Approver: approver})
			call := schema.ToolCall{Name: "host_echo", Arguments: json.RawMessage(tc.first)}
			if err := coordinator.Authorize(t.Context(), call); err != nil {
				t.Fatal(err)
			}
			approver.decision.Kind = UserDeny
			call.Arguments = json.RawMessage(tc.next)
			if err := coordinator.Authorize(t.Context(), call); err == nil {
				t.Errorf("changed arguments reused the session grant")
			}
			if got := Classify("", "", SourceMain, call).Request.Arguments; got != tc.next {
				t.Errorf("approval lost original object members or order: %s", got)
			}
		})
	}
}

/* lateReviewer simulates cancellation while a separate reviewer evaluates a tool. */
type lateReviewer struct {
	cancel   context.CancelFunc
	decision ReviewDecision
}

/* Review delivers the model decision after the parent operation stops. */
func (r lateReviewer) Review(context.Context, Request, Evidence) (ReviewResult, error) {
	r.cancel()
	return ReviewResult{Decision: r.decision}, nil
}

/* TestCancelledReviewDoesNotApproveOrEscalate guards both reviewer response branches. */
func TestCancelledReviewDoesNotApproveOrEscalate(t *testing.T) {
	for _, decision := range []ReviewDecision{ReviewApprove, ReviewEscalate} {
		t.Run(string(decision), func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			approver := &fakeApprover{decision: UserDecision{Kind: UserAllowSession}}
			c := NewCoordinator(Config{State: NewState(ModeApprove, false), Approver: approver, Reviewer: lateReviewer{cancel, decision}})
			err := c.Authorize(ctx, toolCall("bash", map[string]string{"command": "go test"}), reviewableCapability("bash go test"))
			if !errors.Is(err, context.Canceled) || approver.calls != 0 {
				t.Fatalf("late %s: err=%v user approvals=%d", decision, err, approver.calls)
			}
		})
	}
}

func TestRegistryDecoratorDeniesBeforeExecuteAndDisablesParallel(t *testing.T) {
	registry := tools.NewRegistry()
	registry.Register(fakeTool{name: "danger"})
	coordinator := NewCoordinator(Config{
		State:     NewState(ModeAsk, false),
		Workspace: t.TempDir(),
		CWD:       t.TempDir(),
		Approver:  &fakeApprover{decision: UserDecision{Kind: UserDeny}},
	})
	wrapped := DecorateRegistry(registry, coordinator)
	if wrapped.IsParallelSafe("danger") {
		t.Fatal("permission registry must not be parallel-safe")
	}
	result := wrapped.Execute(context.Background(), schema.ToolCall{ID: "1", Name: "danger", Arguments: json.RawMessage(`{}`)})
	if !result.IsError {
		t.Fatalf("Execute() IsError = false, want true")
	}
}

func TestRegistryDecoratorDoesNotPromptForUnknownTool(t *testing.T) {
	registry := tools.NewRegistry()
	approver := &fakeApprover{decision: UserDecision{Kind: UserAllowOnce}}
	coordinator := NewCoordinator(Config{
		State:     NewState(ModeAsk, false),
		Workspace: t.TempDir(),
		CWD:       t.TempDir(),
		Approver:  approver,
	})
	wrapped := DecorateRegistry(registry, coordinator)

	result := wrapped.Execute(context.Background(), schema.ToolCall{ID: "1", Name: "missing_tool", Arguments: json.RawMessage(`{}`)})
	if !result.IsError {
		t.Fatalf("Execute() IsError = false, want true")
	}
	if approver.calls != 0 {
		t.Fatalf("approver calls = %d, want 0", approver.calls)
	}
}

func TestRegistryDecoratorSendsToolWithoutCapabilitiesDirectlyToUser(t *testing.T) {
	registry := tools.NewRegistry()
	registry.Register(fakeTool{name: "unclassified"})
	reviewer := &capturingReviewer{result: ReviewResult{
		Decision:          ReviewApprove,
		Risk:              RiskLow,
		UserAuthorization: AuthorizationHigh,
		Rationale:         "model guessed that it was safe",
	}}
	approver := &fakeApprover{decision: UserDecision{Kind: UserAllowOnce}}
	coordinator := NewCoordinator(Config{
		State: NewState(ModeApprove, false), Workspace: t.TempDir(), CWD: t.TempDir(), Reviewer: reviewer, Approver: approver,
	})
	wrapper := DecorateRegistry(registry, coordinator)

	result := wrapper.Execute(context.Background(), schema.ToolCall{ID: "1", Name: "unclassified", Arguments: json.RawMessage(`{}`)})
	if result.IsError {
		t.Fatalf("Execute() error = %s", result.Output)
	}
	if reviewer.calls != 0 {
		t.Fatalf("reviewer calls = %d, want 0", reviewer.calls)
	}
	if approver.calls != 1 {
		t.Fatalf("approver calls = %d, want 1", approver.calls)
	}
}

func TestCoordinatorPassesInjectedEvidenceToReviewer(t *testing.T) {
	reviewer := &capturingReviewer{result: ReviewResult{
		Decision:          ReviewApprove,
		Risk:              RiskLow,
		UserAuthorization: AuthorizationMedium,
		Rationale:         "scoped",
	}}
	coordinator := NewCoordinator(Config{
		State:     NewState(ModeApprove, false),
		Workspace: t.TempDir(),
		CWD:       t.TempDir(),
		Reviewer:  reviewer,
		Evidence: func(request Request) Evidence {
			return Evidence{Text: "trusted current user task"}
		},
	})

	if err := coordinator.Authorize(context.Background(), toolCall("bash", map[string]string{"command": "go test ./..."}), reviewableCapability("bash go test ./...")); err != nil {
		t.Fatalf("Authorize() error = %v", err)
	}
	if reviewer.evidence.Text != "trusted current user task" {
		t.Fatalf("review evidence = %q, want injected task context", reviewer.evidence.Text)
	}
}

func TestCoordinatorWithSourceDoesNotReuseMainGrant(t *testing.T) {
	state := NewState(ModeAsk, false)
	parentApprover := &fakeApprover{decision: UserDecision{Kind: UserAllowSession}}
	parent := NewCoordinator(Config{
		State: state, Workspace: t.TempDir(), CWD: t.TempDir(), Source: SourceMain, Approver: parentApprover,
	})
	childApprover := &fakeApprover{decision: UserDecision{Kind: UserAllowOnce}}
	child := parent.WithSource(SourceSubagent)
	child.approver = childApprover
	call := toolCall("bash", map[string]string{"command": "go test ./..."})

	if err := parent.Authorize(context.Background(), call); err != nil {
		t.Fatalf("parent Authorize() error = %v", err)
	}
	if err := child.Authorize(context.Background(), call); err != nil {
		t.Fatalf("child Authorize() error = %v", err)
	}
	if childApprover.calls != 1 {
		t.Fatalf("child approver calls = %d, want 1", childApprover.calls)
	}
}

func TestRegistryDecoratorsKeepEvidenceProvidersIsolated(t *testing.T) {
	reviewer := &capturingReviewer{result: ReviewResult{
		Decision:          ReviewApprove,
		Risk:              RiskLow,
		UserAuthorization: AuthorizationMedium,
		Rationale:         "scoped",
	}}
	parent := NewCoordinator(Config{
		State: NewState(ModeApprove, false), Workspace: t.TempDir(), CWD: t.TempDir(), Source: SourceMain, Reviewer: reviewer,
	})
	child := parent.WithSource(SourceSubagent)
	mainRegistry := tools.NewRegistry()
	mainRegistry.Register(assessingFakeTool{fakeTool: fakeTool{name: "reviewable"}})
	childRegistry := tools.NewRegistry()
	childRegistry.Register(assessingFakeTool{fakeTool: fakeTool{name: "reviewable"}})
	main := DecorateRegistry(mainRegistry, parent, func(Request) Evidence { return Evidence{Text: "main evidence"} })
	subagent := DecorateRegistry(childRegistry, child, func(Request) Evidence { return Evidence{Text: "child evidence"} })
	call := schema.ToolCall{ID: "1", Name: "reviewable", Arguments: json.RawMessage(`{}`)}

	if result := main.Execute(context.Background(), call); result.IsError {
		t.Fatalf("main Execute() error = %s", result.Output)
	}
	call.ID = "2"
	if result := subagent.Execute(context.Background(), call); result.IsError {
		t.Fatalf("subagent Execute() error = %s", result.Output)
	}
	if len(reviewer.evidences) != 2 || reviewer.evidences[0].Text != "main evidence" || reviewer.evidences[1].Text != "child evidence" {
		t.Fatalf("review evidences = %#v", reviewer.evidences)
	}
}

type fakeApprover struct {
	decision UserDecision
	calls    int
}

func (a *fakeApprover) Approve(ctx context.Context, request ApprovalRequest) (UserDecision, error) {
	a.calls++
	return a.decision, nil
}

type fakeStateSink struct {
	stateChanges int
}

func (s *fakeStateSink) OnReviewStart(request Request)                       {}
func (s *fakeStateSink) OnReviewRetry(request Request, attempt int)          {}
func (s *fakeStateSink) OnAutoApproved(request Request, result ReviewResult) {}
func (s *fakeStateSink) OnEscalated(request Request, result ReviewResult)    {}
func (s *fakeStateSink) OnPermissionStateChanged()                           { s.stateChanges++ }

type capturingReviewer struct {
	result    ReviewResult
	evidence  Evidence
	evidences []Evidence
	calls     int
}

func (r *capturingReviewer) Review(ctx context.Context, request Request, evidence Evidence) (ReviewResult, error) {
	r.calls++
	r.evidence = evidence
	r.evidences = append(r.evidences, evidence)
	return r.result, nil
}

type fakeTool struct{ name string }

func (t fakeTool) Name() string { return t.name }
func (t fakeTool) Definition() schema.ToolDefinition {
	return schema.ToolDefinition{Name: t.name, InputSchema: map[string]any{"type": "object"}}
}
func (t fakeTool) Execute(ctx context.Context, args json.RawMessage) (string, error) {
	return "ok", nil
}
func (t fakeTool) ParallelSafe() bool { return true }

type assessingFakeTool struct{ fakeTool }

func (t assessingFakeTool) AssessPermission(toolpolicy.Context, json.RawMessage) (toolpolicy.Assessment, error) {
	return reviewableCapability(t.Name()), nil
}

func reviewableCapability(action string) toolpolicy.Assessment {
	return toolpolicy.Assessment{
		Behavior: toolpolicy.BehaviorReviewable,
		Action:   action,
		Effects:  []toolpolicy.Effect{toolpolicy.EffectExecute},
		Scope:    toolpolicy.ScopeWorkspace,
		RiskHint: toolpolicy.RiskMedium,
		Reason:   "test reviewable capability",
		Commands: []string{action},
	}
}
