package permission

import (
	"context"
	"testing"
)

/* TestFrozenCoordinatorKeepsInvocationModeAndSharedSessionGrants separates future mode changes from active execution. */
func TestFrozenCoordinatorKeepsInvocationModeAndSharedSessionGrants(t *testing.T) {
	state := NewState(ModeAsk, false)
	approver := &fakeApprover{decision: UserDecision{Kind: UserAllowSession}}
	coordinator := NewCoordinator(Config{State: state, Workspace: t.TempDir(), Approver: approver})
	frozen := coordinator.FreezeMode(nil).WithSource(SourceMain)
	state.ActivateFullAccess(false)
	call := toolCall("bash", map[string]string{"command": "controlled fixture"})
	if err := frozen.Authorize(context.Background(), call); err != nil {
		t.Fatal(err)
	}
	if approver.calls != 1 || state.Snapshot().SessionGrantCount != 1 {
		t.Fatalf("active mode/grant changed: calls=%d state=%#v", approver.calls, state.Snapshot())
	}
	state.SetSelected(ModeAsk, false)
	if err := coordinator.Authorize(context.Background(), call); err != nil {
		t.Fatal(err)
	}
	if approver.calls != 1 {
		t.Fatal("invocation session grant was not retained for future runs")
	}
	state.ClearGrants()
	if err := frozen.Authorize(context.Background(), call); err != nil {
		t.Fatal(err)
	}
	if approver.calls != 2 {
		t.Fatal("explicit grant revocation was ignored")
	}
}

/* TestFrozenCoordinatorUsesBoundReviewer retains the selected provider's reviewer for one invocation. */
func TestFrozenCoordinatorUsesBoundReviewer(t *testing.T) {
	state := NewState(ModeApprove, false)
	previous := &capturingReviewer{result: ReviewResult{Decision: ReviewApprove}}
	selected := &capturingReviewer{result: ReviewResult{Decision: ReviewApprove}}
	c := NewCoordinator(Config{State: state, Workspace: t.TempDir(), Reviewer: previous})
	frozen := c.FreezeMode(selected)
	state.SetSelected(ModeAsk, false)
	if err := frozen.Authorize(context.Background(), toolCall("bash", map[string]string{"command": "go test ./..."}), reviewableCapability("go test ./...")); err != nil {
		t.Fatal(err)
	}
	if selected.calls != 1 || previous.calls != 0 {
		t.Fatalf("reviewers selected=%d previous=%d", selected.calls, previous.calls)
	}
}
