package agent

/* Status identifies a terminal execution outcome. */
type Status string

const (
	/* StatusSucceeded marks successful canonical completion. */
	StatusSucceeded Status = "succeeded"
	/* StatusFailed marks an execution or validation failure. */
	StatusFailed Status = "failed"
	/* StatusCancelled distinguishes caller cancellation/timeout from success. */
	StatusCancelled Status = "cancelled"
)

/* Usage is normalized model token accounting retained in execution results. */
type Usage struct {
	/* InputTokens counts model input tokens. */
	InputTokens int64 `json:"inputTokens"`
	/* OutputTokens counts model output tokens. */
	OutputTokens int64 `json:"outputTokens"`
	/* CacheCreationTokens counts tokens written to provider cache. */
	CacheCreationTokens int64 `json:"cacheCreationTokens"`
	/* CacheReadTokens counts tokens read from provider cache. */
	CacheReadTokens int64 `json:"cacheReadTokens"`
}

/* Artifact references non-authoritative execution evidence on the host. */
type Artifact struct {
	/* Kind describes the artifact, such as transcript, metrics or trace. */
	Kind string `json:"kind,omitempty"`
	/* Path is the supported host artifact location. */
	Path string `json:"path"`
}

/* Warning is an attributable nonterminal diagnostic, including hook/sink errors. */
type Warning struct {
	/* Source identifies the hook, sink or other diagnostic origin. */
	Source string `json:"source"`
	/* Operation identifies the operation that produced the warning. */
	Operation string `json:"operation,omitempty"`
	/* Phase identifies a hook/execution phase when applicable. */
	Phase string `json:"phase,omitempty"`
	/* Message is the diagnostic text. */
	Message string `json:"message"`
}

/*
RunResult preserves all known canonical evidence even when Run also returns
an error. Unknown IDs remain empty; adapters must not invent a run after a
pre-admission failure or erase partial evidence using presentation filtering.
*/
type RunResult struct {
	/* SessionID identifies the owning session when known. */
	SessionID string `json:"sessionID,omitempty"`
	/* RunID identifies the admitted run when known. */
	RunID string `json:"runID,omitempty"`
	/* Status distinguishes success, failure and cancellation. */
	Status Status `json:"status"`
	/* FinishReason retains the canonical core finish reason. */
	FinishReason string `json:"finishReason,omitempty"`
	/* FinalMessage is the available final/partial assistant text. */
	FinalMessage string `json:"finalMessage,omitempty"`
	/* CommittedMessage is the available durably committed assistant text. */
	CommittedMessage string `json:"committedMessage,omitempty"`
	/* TurnCount is the number of executed turns. */
	TurnCount int `json:"turnCount"`
	/* Usage retains available token accounting. */
	Usage Usage `json:"usage"`
	/* Partial marks canonical partial execution evidence. */
	Partial bool `json:"partial"`
	/* ErrorKind retains the core's canonical error classification. */
	ErrorKind string `json:"errorKind,omitempty"`
	/* Failure is structured terminal failure/cancellation information. */
	Failure *Failure `json:"failure,omitempty"`
	/* Artifacts contains the known non-authoritative artifact references. */
	Artifacts []Artifact `json:"artifacts,omitempty"`
	/* Warnings contains nonterminal run diagnostics. */
	Warnings []Warning `json:"warnings,omitempty"`
}
