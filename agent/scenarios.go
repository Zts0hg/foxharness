package agent

import "encoding/json"

/*
ScenarioRequest selects a public package entry and structured arguments.
Skill entries accept a JSON string array; worker entries accept their declared
object schema. Adapters must not join a skill slice for legacy raw reparsing.
*/
type ScenarioRequest struct {
	/* EntryID is the explicit package:entry identity. */
	EntryID string `json:"entryID"`
	/* Arguments retains the entry's structured JSON argument values. */
	Arguments json.RawMessage `json:"arguments"`
	/* Options narrows/selects supported execution values for this invocation. */
	Options RunOptions `json:"options"`
}

/*
ScenarioResult combines invocation evidence with every executed core stage.
Worker output supplements rather than redefines canonical run outcomes. Failed
or cancelled stages cannot be hidden by a worker returning successful JSON.
*/
type ScenarioResult struct {
	/* InvocationID identifies this scenario invocation when known. */
	InvocationID string `json:"invocationID,omitempty"`
	/* EntryID is the selected package:entry identity. */
	EntryID string `json:"entryID"`
	/* Status is the invocation's terminal outcome. */
	Status Status `json:"status"`
	/* Output is supplemental structured worker output when available. */
	Output json.RawMessage `json:"output,omitempty"`
	/* Runs contains every executed stage, including failed/cancelled stages and the canonical child outcome of an executed fork. */
	Runs []RunResult `json:"runs,omitempty"`
	/* Warnings contains invocation diagnostics independent of any run, such as preparation/after-hook failures that retain their non-blocking semantics. */
	Warnings []Warning `json:"warnings,omitempty"`
	/* Failure includes invocation/transport/outer child cleanup failure. */
	Failure *Failure `json:"failure,omitempty"`
}
