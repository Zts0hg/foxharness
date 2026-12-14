package agent

/* ErrorCode identifies a supported failure independently of diagnostic prose. */
type ErrorCode string

const (
	/* CodeInvalidConfiguration identifies invalid host/session/model configuration. */
	CodeInvalidConfiguration ErrorCode = "invalid_configuration"
	/* CodeInvalidArguments identifies invalid run or scenario input. */
	CodeInvalidArguments ErrorCode = "invalid_arguments"
	/* CodeUnknownEntry identifies a missing/unrecognized public entry identity. */
	CodeUnknownEntry ErrorCode = "unknown_entry"
	/* CodeEntryUnavailable identifies a declared entry that is not enabled. */
	CodeEntryUnavailable ErrorCode = "entry_unavailable"
	/* CodePackageRejected identifies incompatible or invalid package selection. */
	CodePackageRejected ErrorCode = "package_rejected"
	/* CodeSessionBusy is retryable only after the active operation completes. */
	CodeSessionBusy ErrorCode = "session_busy"
	/* CodeSessionClosed rejects new operations after close stops admissions. */
	CodeSessionClosed ErrorCode = "session_closed"
	/* CodeRecoveryRequired retains session state needed for finish recovery. */
	CodeRecoveryRequired ErrorCode = "recovery_required"
	/* CodeCancelled retains cancellation/timeout classification. */
	CodeCancelled ErrorCode = "cancelled"
	/* CodeExecutionFailed identifies failed core, worker or tool execution. */
	CodeExecutionFailed ErrorCode = "execution_failed"
	/* CodePermissionDenied identifies denied or unavailable required approval. */
	CodePermissionDenied ErrorCode = "permission_denied"
)

/*
Failure carries an attributed diagnostic and optional process-local cause.
An observed tool failure does not by itself determine the terminal run status.
Use errors.As to inspect Code and errors.Is through Unwrap for context causes.
Cause is never part of a package/wire JSON payload.
*/
type Failure struct {
	/* Code is the stable supported failure classification. */
	Code ErrorCode `json:"code"`
	/* Message is the attributable diagnostic text. */
	Message string `json:"message"`
	/* Phase identifies the operation/phase that failed when known. */
	Phase string `json:"phase,omitempty"`
	/* SessionID identifies the owning session when known. */
	SessionID string `json:"sessionID,omitempty"`
	/* RunID identifies the admitted run when known. */
	RunID string `json:"runID,omitempty"`
	/* InvocationID identifies the scenario invocation when applicable. */
	InvocationID string `json:"invocationID,omitempty"`
	/* EntryID identifies the scenario entry when applicable. */
	EntryID string `json:"entryID,omitempty"`
	/* CallID identifies the tool execution when applicable. */
	CallID string `json:"callID,omitempty"`
	/* Retryable means a documented lifecycle retry may succeed; it never authorizes automatic replay of model/tool side effects. */
	Retryable bool `json:"retryable,omitempty"`
	/* Cause retains the local error chain without serialization. */
	Cause error `json:"-"`
}

/* Error returns the public message without appending a possibly private cause. */
func (f *Failure) Error() string {
	if f == nil {
		return ""
	}
	if f.Message != "" {
		return f.Message
	}
	return string(f.Code)
}

/* Unwrap preserves the process-local cause for errors.Is and errors.As. */
func (f *Failure) Unwrap() error {
	if f == nil {
		return nil
	}
	return f.Cause
}
