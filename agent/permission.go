package agent

import (
	"context"
	"encoding/json"
)

/* PermissionRequest is an owned approval prompt produced by core assessment. */
type PermissionRequest struct {
	/* SessionID identifies the requesting session. */
	SessionID string `json:"sessionID"`
	/* RunID identifies the requesting core run. */
	RunID string `json:"runID"`
	/* CallID identifies the assessed tool invocation. */
	CallID string `json:"callID"`
	/* ToolName is the assessed execution name. */
	ToolName string `json:"toolName"`
	/* Arguments contains the assessed tool input. */
	Arguments json.RawMessage `json:"arguments"`
	/* Action describes the assessed action. */
	Action string `json:"action,omitempty"`
	/* Reason is the available review/escalation explanation. */
	Reason string `json:"reason,omitempty"`
	/* Risk is the available canonical risk classification. */
	Risk string `json:"risk,omitempty"`
	/* Source identifies the assessed main/child/skill/fork path. */
	Source string `json:"source,omitempty"`
	/* WorkDir is the assessed working directory. */
	WorkDir string `json:"workDir,omitempty"`
	/* Workspace is the assessed workspace boundary. */
	Workspace string `json:"workspace,omitempty"`
}

/* PermissionDecision is an explicit response within the existing core policy. */
type PermissionDecision string

const (
	/* PermissionAllowOnce approves only the assessed request. */
	PermissionAllowOnce PermissionDecision = "allow_once"
	/* PermissionAllowSession requests the existing exact session grant semantics. */
	PermissionAllowSession PermissionDecision = "allow_session"
	/* PermissionDeny denies the assessed request; Feedback may explain why. */
	PermissionDeny PermissionDecision = "deny"
)

/* PermissionResponse supplies a user decision without replacing core assessment. */
type PermissionResponse struct {
	/* Decision is the explicit supported approval/denial choice. */
	Decision PermissionDecision `json:"decision"`
	/* Feedback is optional denial feedback for the existing permission flow. */
	Feedback string `json:"feedback,omitempty"`
}

/* PermissionResponder supplies user responses; absence never implies approval. */
type PermissionResponder interface {
	/* Respond receives an owned assessed request and returns an explicit response. */
	Respond(context.Context, PermissionRequest) (PermissionResponse, error)
}

/* PermissionResponderFunc adapts a process-local approval callback. */
type PermissionResponderFunc func(context.Context, PermissionRequest) (PermissionResponse, error)

/* Respond invokes the callback. A nil callback cannot approve and returns denial. */
func (f PermissionResponderFunc) Respond(ctx context.Context, request PermissionRequest) (PermissionResponse, error) {
	if f == nil {
		return PermissionResponse{Decision: PermissionDeny}, nil
	}
	return f(ctx, request)
}
