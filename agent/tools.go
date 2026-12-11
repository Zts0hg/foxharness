package agent

import (
	"context"
	"encoding/json"
)

/* ToolDefinition describes a supported model-visible tool and input contract. */
type ToolDefinition struct {
	/* Name is the exact execution name used for selection and invocation. */
	Name string `json:"name"`
	/* Description explains the supported tool behavior. */
	Description string `json:"description"`
	/* InputSchema is the supported JSON schema for tool arguments. */
	InputSchema json.RawMessage `json:"inputSchema"`
}

/*
ToolRegistration is a host-owned callback registration, not package metadata.
ReadOnly/ParallelSafe default conservatively to false. Only host policy may
relax them; registering a tool does not bypass core permission/capability rules.
*/
type ToolRegistration struct {
	/* Definition advertises the same name/schema used by the executor. */
	Definition ToolDefinition `json:"definition"`
	/* Execute is the process-local implementation and is never serialized. */
	Execute ToolFunc `json:"-"`
	/* ReadOnly is host-trusted classification, never a package self-assertion. */
	ReadOnly bool `json:"-"`
	/* ParallelSafe is host-trusted scheduling classification. */
	ParallelSafe bool `json:"-"`
}

/*
ToolFunc executes under the owning core run's context and constraints.
It does not grant permission to start a run on the active parent session.
*/
type ToolFunc func(context.Context, ToolCall) (ToolResult, error)

/* ToolCall carries owned arguments and ordinary/child/scenario correlation. */
type ToolCall struct {
	/* SessionID identifies the owning session. */
	SessionID string `json:"sessionID"`
	/* RunID identifies the owning core run. */
	RunID string `json:"runID"`
	/* CallID identifies this tool execution within its run. */
	CallID string `json:"callID"`
	/* InvocationID optionally attributes a tool to a scenario; it grants no workflow token or core.run capability. Ordinary calls omit it. */
	InvocationID string `json:"invocationID,omitempty"`
	/* Name is the actual selected execution name. */
	Name string `json:"name"`
	/* Arguments contains the validated structured input. */
	Arguments json.RawMessage `json:"arguments"`
}

/*
ToolResult contains supported text/JSON content and an explicit tool failure.
A tool-level failure is evidence for the core, not independent authority to mark
the containing run successful or failed.
*/
type ToolResult struct {
	/* Text is the available textual tool content. */
	Text string `json:"text,omitempty"`
	/* Structured is optional structured JSON content. */
	Structured json.RawMessage `json:"structured,omitempty"`
	/* Failure identifies an explicit tool-level failure when present. */
	Failure *Failure `json:"failure,omitempty"`
}
