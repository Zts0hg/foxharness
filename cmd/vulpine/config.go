package main

import (
	"github.com/Zts0hg/vulpine/internal/childruntime"
	"github.com/Zts0hg/vulpine/internal/llmconfig"
	"github.com/Zts0hg/vulpine/internal/subagent"
)

type childRunnerFactory func(childruntime.Config) subagent.Runner

type vulpineConfig struct {
	BindConnection  func(*tuiRuntimeComposition)
	WorkDir         string
	Prompt          string
	Model           string
	LLM             llmconfig.CLIOverrides
	ResolvedLLM     llmconfig.ResolvedConfig
	EffortOverride  string
	EnableThinking  bool
	MaxTurns        int
	SessionID       string
	ContinueSession bool
	NewSession      bool
	Interactive     bool
	NewChildRunner  childRunnerFactory
}
