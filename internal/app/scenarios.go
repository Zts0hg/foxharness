package app

import (
	"context"
	"encoding/json"
	"time"
)

/* ScenarioOptions contains supported selections without importing public assembly contracts. */
type ScenarioOptions struct {
	/* Model and Effort select supported values within the frozen invocation. */
	Model, Effort string
	/* AllowedTools preserves nil inheritance and explicit-empty denial. */
	AllowedTools []string
	/* MaxTurns and Timeout optionally narrow supported bounds. */
	MaxTurns *int
	Timeout  *time.Duration
}

/* ScenarioCommand carries an explicit entry and its original structured JSON arguments. */
type ScenarioCommand struct {
	/* EntryID is the stable package:entry identity. */
	EntryID string
	/* Arguments is a string array for skills or a declared object for workers. */
	Arguments json.RawMessage
	/* Options narrows the invocation's frozen supported configuration. */
	Options ScenarioOptions
}

/* ScenarioFailure attributes failures without exposing a worker or concrete runtime. */
type ScenarioFailure struct {
	/* Code is the stable diagnostic category. */
	Code string
	/* Message describes the failed condition and consequence. */
	Message string
	/* Phase and identities retain known execution attribution. */
	Phase, Package, EntryID, InvocationID, SessionID, RunID, CallID string
	/* Retryable identifies a supported lifecycle retry, never implicit effect replay. */
	Retryable bool
	/* Cause preserves an in-process error chain. */
	Cause error
}

/* Error returns the attributed diagnostic text. */
func (f *ScenarioFailure) Error() string { return f.Message }

/* Unwrap retains the original in-process failure. */
func (f *ScenarioFailure) Unwrap() error { return f.Cause }

/* ScenarioRunResult carries a complete executed stage with its terminal classification. */
type ScenarioRunResult struct {
	/* Run retains canonical run evidence. */
	Run RunOutcome
	/* Status distinguishes succeeded, failed and cancelled execution. */
	Status string
	/* Failure retains the known stage failure. */
	Failure *ScenarioFailure
}

/* ScenarioOutcome is the single terminal result for an outer invocation. */
type ScenarioOutcome struct {
	/* InvocationID and EntryID preserve the selected operation identity. */
	InvocationID, EntryID string
	/* Status describes the whole invocation. */
	Status string
	/* Output is supplemental worker JSON, independent of core execution results. */
	Output json.RawMessage
	/* Runs includes every executed stage, including failed or cancelled stages. */
	Runs []ScenarioRunResult
	/* Warnings retains nonterminal preparation and hook diagnostics. */
	Warnings []Warning
	/* Failure describes the terminal invocation failure when present. */
	Failure *ScenarioFailure
}

/* ScenarioEntry describes an explicit startup entry for completion and selection. */
type ScenarioEntry struct {
	/* ID, Package and Name identify the declared entry. */
	ID, Package, Name string
	/* Kind distinguishes skill and worker argument contracts. */
	Kind string
	/* Description presents the available entry purpose. */
	Description string
	/* ArgumentsSchema describes structured entry arguments. */
	ArgumentsSchema json.RawMessage
}

/* ScenarioCatalog is the current host's fixed entry and package status view. */
type ScenarioCatalog struct {
	/* Entries contains enabled explicitly published entries. */
	Entries []ScenarioEntry
	/* Packages attributes rejected or unavailable selections. */
	Packages []PackageState
}

/* ScenarioNotification is ordered invocation progress, separate from ordinary terminal presentation. */
type ScenarioNotification struct {
	/* InvocationID and EntryID correlate stage and progress facts. */
	InvocationID, EntryID string
	/* Sequence orders all invocation facts. */
	Sequence uint64
	/* Fact retains canonical run facts and scenario boundary kinds. */
	Fact Notification
	/* Data retains supplemental structured progress. */
	Data json.RawMessage
	/* Failure describes an observed failure without owning terminal state. */
	Failure *ScenarioFailure
}

/* ScenarioSink consumes synchronous observations and must return promptly. */
type ScenarioSink interface {
	/* NotifyScenario receives one owned ordered observation. */
	NotifyScenario(context.Context, ScenarioNotification)
}

/* ScenarioBinding freezes the selected session and supplies a stage body without outer readmission. */
type ScenarioBinding struct {
	/* State identifies the invocation's selected session and collaboration mode. */
	State InteractiveSessionState
	/* Options contains frozen invocation defaults and ceilings. */
	Options ScenarioOptions
	/* Run executes one core stage, retaining before/after hooks and complete outcomes. */
	Run func(context.Context, RunCommand, NotificationSink) (RunOutcome, error)
}

/* ScenarioExecutor is injected by the composition root and owns no application admission. */
type ScenarioExecutor interface {
	/* Catalog returns the fixed entry metadata and current availability diagnostics. */
	Catalog() ScenarioCatalog
	/* Invoke dispatches one explicit entry using only the supplied frozen binding. */
	Invoke(context.Context, ScenarioCommand, ScenarioBinding, ScenarioSink) (ScenarioOutcome, error)
}

/* ScenarioApplication is an additive optional capability for interactive hosts. */
type ScenarioApplication interface {
	/* ScenarioCatalog returns available entries without performing effects. */
	ScenarioCatalog() ScenarioCatalog
	/* InvokeScenario admits one outer operation and returns its complete outcome. */
	InvokeScenario(context.Context, ScenarioCommand, ScenarioSink) (ScenarioOutcome, error)
}
