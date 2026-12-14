package extension

import (
	"context"
	"encoding/json"

	"github.com/Zts0hg/foxharness/agent"
)

const (
	/* WireVersion is negotiated independently from host and package versions. */
	WireVersion = 1
	/* MaxFrameBytes bounds one JSON object, excluding its newline. */
	MaxFrameBytes = 4 << 20
	/* MaxValueBytes bounds schema declarations and invocation arguments. */
	MaxValueBytes = 1 << 20
)

/* Core grants only invocation-bound stage execution and nonterminal progress. */
type Core interface {
	/* Run executes a stage through the originating host session. */
	Run(context.Context, agent.RunRequest) (agent.RunResult, error)
	/* Progress sends supplemental observations without terminal authority. */
	Progress(context.Context, json.RawMessage) error
}

/* WorkflowFunc implements one public workflow entry using bound core stages. */
type WorkflowFunc func(context.Context, Invocation, Core) (json.RawMessage, error)

/* EntryRegistration registers executable behavior for a declared workflow entry. */
type EntryRegistration struct {
	/* Name is the local entry identity. */
	Name string
	/* ArgumentsSchema must match the manifest's declared schema identity. */
	ArgumentsSchema json.RawMessage
	/* Run is invoked with a cancellable invocation context. */
	Run WorkflowFunc
}

/* ToolRegistration registers a tool without granting trust or core capabilities. */
type ToolRegistration struct {
	/* Name is the local tool identity, distinct from its provider execution name. */
	Name string
	/* InputSchema must match the declared manifest schema identity. */
	InputSchema json.RawMessage
	/* Execute receives ordinary, child or scenario run correlation. */
	Execute agent.ToolFunc
}

/* Registration supplies the worker's exact executable entries and tools. */
type Registration struct {
	/* Package is the owning package identity. */
	Package string
	/* Entries lists worker workflows; skill entries are executed by the host. */
	Entries []EntryRegistration
	/* Tools lists executable tools, including tool-only packages. */
	Tools []ToolRegistration
}

/* Identity confirms a local capability name and deterministic schema digest. */
type Identity struct {
	/* Name is the local entry or tool name. */
	Name string `json:"name"`
	/* SchemaDigest is the SHA-256 identity of deterministic schema JSON. */
	SchemaDigest string `json:"schemaDigest"`
}

/* Descriptor is the exact worker registration returned during initialization. */
type Descriptor struct {
	/* Package identifies the registered package. */
	Package string `json:"package"`
	/* Entries contains sorted executable workflow identities. */
	Entries []Identity `json:"entries"`
	/* Tools contains sorted tool identities. */
	Tools []Identity `json:"tools"`
}

/* Initialization binds one worker instance to its host and immutable generation. */
type Initialization struct {
	/* WireVersion must equal the helper's supported wire version. */
	WireVersion int `json:"wireVersion"`
	/* HostAPI identifies the host interface release already checked by the host. */
	HostAPI string `json:"hostAPI"`
	/* Package identifies the expected package. */
	Package string `json:"package"`
	/* Generation identifies the selected immutable content. */
	Generation string `json:"generation"`
	/* PackageRoot identifies read-only package resources. */
	PackageRoot string `json:"packageRoot"`
	/* WorkDir is nonsecret host context, not the worker's resource directory. */
	WorkDir string `json:"workDir"`
	/* Probe forbids scenario and tool execution during candidate validation. */
	Probe bool `json:"probe"`
	/* Expected is the manifest-derived executable registration. */
	Expected Descriptor `json:"expected"`
}

/* Invocation carries a workflow request and its lifetime-bound stage token. */
type Invocation struct {
	/* InvocationID identifies the owning scenario execution. */
	InvocationID string `json:"invocationID"`
	/* SessionID identifies the originating session. */
	SessionID string `json:"sessionID"`
	/* Entry identifies the local workflow entry. */
	Entry string `json:"entry"`
	/* Token can be used only for stages of this active invocation. */
	Token string `json:"token"`
	/* Arguments is the host-validated object input. */
	Arguments json.RawMessage `json:"arguments"`
	/* Options contains the supported frozen invocation defaults/ceilings. */
	Options agent.RunOptions `json:"options"`
}

/* Execution correlates a tool request with its owning run and cancellation. */
type Execution struct {
	/* ExecutionID uniquely identifies this worker execution for cancellation. */
	ExecutionID string `json:"executionID"`
	/* Tool selects the declared local tool implementation. */
	Tool string `json:"tool"`
	/* Call retains session/run/call and optional scenario attribution. */
	Call agent.ToolCall `json:"call"`
}

/* Cancellation identifies an invocation or individual execution to cancel. */
type Cancellation struct {
	/* ID is the exact lifetime-owned invocation/execution identity. */
	ID string `json:"id"`
}

/* CoreRunRequest carries a bound workflow capability and supported stage input. */
type CoreRunRequest struct {
	/* InvocationID identifies the active owning invocation. */
	InvocationID string `json:"invocationID"`
	/* Token is the opaque session-bound capability issued by the host. */
	Token string `json:"token"`
	/* Request supplies the stage task and supported narrowing selections. */
	Request agent.RunRequest `json:"request"`
}

/* Progress reports nonterminal supplemental workflow data. */
type Progress struct {
	/* InvocationID attributes this notification to active work. */
	InvocationID string `json:"invocationID"`
	/* Data is bounded structured progress, without outcome authority. */
	Data json.RawMessage `json:"data"`
}

/* PartialOutcome preserves typed evidence when a JSON-RPC call fails. */
type PartialOutcome struct {
	/* Run retains the known core stage result with its failure. */
	Run *agent.RunResult `json:"run,omitempty"`
	/* Tool retains a known partial tool result. */
	Tool *agent.ToolResult `json:"tool,omitempty"`
	/* Output retains supplemental partial workflow output. */
	Output json.RawMessage `json:"output,omitempty"`
	/* Failure is a public diagnostic without process-local causes. */
	Failure *agent.Failure `json:"failure,omitempty"`
}

/* RPCError is a wire failure carrying typed partial evidence in data. */
type RPCError struct {
	/* Code is the JSON-RPC error code. */
	Code int `json:"code"`
	/* Message is a bounded public diagnostic. */
	Message string `json:"message"`
	/* Data retains partial results and their attributed failure. */
	Data PartialOutcome `json:"data"`
}

/* Error reports the public wire diagnostic. */
func (e *RPCError) Error() string { return e.Message }

/* Unwrap exposes the typed public failure, when present. */
func (e *RPCError) Unwrap() error {
	if e.Data.Failure == nil {
		return nil
	}
	return e.Data.Failure
}
