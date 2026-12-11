package agent

import (
	"context"
	"encoding/json"
)

/* EventKind identifies an ordered, non-intercepting execution observation. */
type EventKind string

const (
	/* EventRunStarted marks core run admission/start. */
	EventRunStarted EventKind = "run_started"
	/* EventMessage carries available complete assistant text. */
	EventMessage EventKind = "message"
	/* EventMessageDelta carries a streamed assistant text delta. */
	EventMessageDelta EventKind = "message_delta"
	/* EventThinking identifies an observed thinking phase. */
	EventThinking EventKind = "thinking"
	/* EventContextCompacted marks canonical committed context reduction. */
	EventContextCompacted EventKind = "compaction"
	/* EventToolCall identifies an observed tool invocation. */
	EventToolCall EventKind = "tool_call"
	/* EventToolResult identifies an observed correlated tool result. */
	EventToolResult EventKind = "tool_result"
	/* EventRunCompleted marks successful core run completion. */
	EventRunCompleted EventKind = "run_completed"
	/* EventRunError marks a failed/cancelled core run. */
	EventRunError EventKind = "run_error"
	/* EventInvocationStarted marks scenario invocation start. */
	EventInvocationStarted EventKind = "invocation_started"
	/* EventStageStarted marks a scenario core-stage boundary. */
	EventStageStarted EventKind = "stage_started"
	/* EventStageCompleted marks a completed scenario core-stage boundary. */
	EventStageCompleted EventKind = "stage_completed"
	/* EventInvocationCompleted marks the scenario's terminal boundary. */
	EventInvocationCompleted EventKind = "invocation_completed"
	/* EventScenarioProgress carries nonterminal worker workflow progress. */
	EventScenarioProgress EventKind = "scenario_progress"
)

/*
Event is an owned observation, never an interception or runtime mutation port.
Hosts copy mutable payloads before delivery and preserve canonical fact order;
scenario adapters serialize invocation/stage observations around those facts.
*/
type Event struct {
	/* Kind identifies the observation. */
	Kind EventKind `json:"kind"`
	/* Sequence orders events in the observed operation. */
	Sequence uint64 `json:"sequence"`
	/* SessionID identifies the owning session when known. */
	SessionID string `json:"sessionID,omitempty"`
	/* RunID identifies the observed core run when known. */
	RunID string `json:"runID,omitempty"`
	/* InvocationID identifies the enclosing scenario when applicable. */
	InvocationID string `json:"invocationID,omitempty"`
	/* EntryID identifies the public scenario entry when applicable. */
	EntryID string `json:"entryID,omitempty"`
	/* Turn is the canonical model turn when applicable. */
	Turn int `json:"turn,omitempty"`
	/* Phase identifies the execution phase when applicable. */
	Phase string `json:"phase,omitempty"`
	/* CallID correlates tool call and result observations. */
	CallID string `json:"callID,omitempty"`
	/* Name identifies the observed tool or named progress source. */
	Name string `json:"name,omitempty"`
	/* Content is the available observed text. */
	Content string `json:"content,omitempty"`
	/* Data is supplemental structured progress, copied before delivery. */
	Data json.RawMessage `json:"data,omitempty"`
	/* Artifact references an observed host artifact when applicable. */
	Artifact *Artifact `json:"artifact,omitempty"`
	/* Failure carries an observed failure without terminal-state authority. */
	Failure *Failure `json:"failure,omitempty"`
}

/*
Observer synchronously receives ordered events and must return promptly.
Run/InvokeScenario reentry on the active session returns CodeSessionBusy. Cancel
is nonblocking; observations do not authorize changing requests/state.
*/
type Observer interface {
	/* Observe receives an owned event and cannot rewrite the originating work. */
	Observe(context.Context, Event)
}

/* ObserverFunc adapts a callback to the observation-only contract. */
type ObserverFunc func(context.Context, Event)

/* Observe invokes the callback; a nil function observes nothing. */
func (f ObserverFunc) Observe(ctx context.Context, event Event) {
	if f != nil {
		f(ctx, event)
	}
}
