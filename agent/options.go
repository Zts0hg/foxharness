package agent

import (
	"encoding/json"
	"time"
)

/*
RunOptions selects supported execution values within inherited capabilities.
The host validates selections before effects; stages cannot widen their frozen
parent ceiling. Zero model/effort and nil bounds inherit applicable defaults.
*/
type RunOptions struct {
	/* Model selects a configured ModelDefinition.ID, not a remote model name. */
	Model string `json:"model,omitempty"`
	/* Effort selects a supported provider effort value. */
	Effort string `json:"effort,omitempty"`
	/* AllowedTools is nil to inherit or a present empty slice to deny all tools. Nonempty selections only narrow the inherited capability ceiling. */
	AllowedTools []string `json:"allowedTools,omitempty"`
	/* MaxTurns optionally selects a supported positive turn bound. */
	MaxTurns *int `json:"maxTurns,omitempty"`
	/* Timeout optionally selects a supported positive task timeout. JSON uses the standard time.Duration integer representation in nanoseconds. */
	Timeout *time.Duration `json:"timeout,omitempty"`
}

/*
MarshalJSON omits inherited tools while preserving an explicit empty array.
Decoding an omitted/null selection into a fresh value inherits; [] denies all.
*/
func (o RunOptions) MarshalJSON() ([]byte, error) {
	type plain RunOptions
	var tools *[]string
	if o.AllowedTools != nil {
		tools = &o.AllowedTools
	}
	return json.Marshal(struct {
		plain
		AllowedTools *[]string `json:"allowedTools,omitempty"`
	}{plain: plain(o), AllowedTools: tools})
}

/* RunRequest submits one task without replacing core policy instructions. */
type RunRequest struct {
	/* Prompt is the task input to execute. */
	Prompt string `json:"prompt"`
	/* DisplayPrompt optionally preserves a presentation form of the task. */
	DisplayPrompt string `json:"displayPrompt,omitempty"`
	/* Options narrows/selects supported execution configuration. */
	Options RunOptions `json:"options"`
}
