package agent

import "context"

/* Host owns public sessions, the fixed startup catalog and package workers. */
type Host interface {
	/* CreateSession creates an Embedded session with the supplied defaults. */
	CreateSession(context.Context, SessionOptions) (Session, error)
	/* OpenSession continues the identified session using supported history semantics. */
	OpenSession(context.Context, string, SessionOptions) (Session, error)
	/* Catalog returns an owned copy of this host's fixed startup catalog. */
	Catalog() Catalog
	/* Close stops admissions, cancels work and releases idle owned resources. Active sessions return a retryable busy failure without releasing resources they still use. The caller waits for their outcomes and retries Close. */
	Close(context.Context) error
}

/* Session is a serial, reusable Embedded session over the authoritative core. */
type Session interface {
	/* Info returns the session identity and artifact locations as an owned value. */
	Info() SessionInfo
	/* Run submits one task and returns all known outcome evidence, even with an error. Concurrent or callback reentry returns CodeSessionBusy. */
	Run(context.Context, RunRequest, Observer) (RunResult, error)
	/* InvokeScenario executes a public package entry on this session. Its stages use core admission while the invocation owns the outer operation. */
	InvokeScenario(context.Context, ScenarioRequest, Observer) (ScenarioResult, error)
	/* Cancel nonblockingly signals the active operation, including from callbacks. */
	Cancel()
	/* Close stops admissions and signals cancellation before returning busy for an active operation. Idle close drains, retries supported finish recovery and releases owned resources; recovery failure retains retryable state. */
	Close(context.Context) error
}

/* SessionOptions provides defaults and tool restrictions for a created/opened session. */
type SessionOptions struct {
	/* Defaults applies supported model, effort, tool and bound selections. Nil tools inherit the host ceiling; an empty selection permits no tools. */
	Defaults RunOptions `json:"defaults"`
}

/* SessionInfo identifies the selected session without exposing runtime state. */
type SessionInfo struct {
	/* ID is the durable session identity used by Host.OpenSession. */
	ID string `json:"id"`
	/* WorkDir is the host-bound working directory for this session. */
	WorkDir string `json:"workDir"`
	/* Directory is the session's artifact directory, when available. */
	Directory string `json:"directory,omitempty"`
	/* TranscriptPath is the persisted transcript location, when available. */
	TranscriptPath string `json:"transcriptPath,omitempty"`
}
