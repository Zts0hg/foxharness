package app

import (
	"context"
	"slices"
)

/* scenarioBusy reports nonblocking outer-operation rejection without claiming admission. */
func scenarioBusy() *ScenarioFailure {
	return &ScenarioFailure{Code: "session_busy", Message: "an active operation prevents scenario or session changes", Phase: "admission", Retryable: true}
}

/* ScenarioCatalog queries the current session's injected fixed catalog. */
func (a *InteractiveRuntimeApplication) ScenarioCatalog() ScenarioCatalog {
	binding := a.currentBinding()
	if binding.Scenarios == nil {
		return ScenarioCatalog{}
	}
	return binding.Scenarios.Catalog()
}

/* InvokeScenario owns one outer admission and never recursively calls the locked ordinary Run method. */
func (a *InteractiveRuntimeApplication) InvokeScenario(ctx context.Context, command ScenarioCommand, sink ScenarioSink) (ScenarioOutcome, error) {
	if !a.scenarioGate.TryLock() {
		return ScenarioOutcome{EntryID: command.EntryID, Status: "failed", Failure: scenarioBusy()}, scenarioBusy()
	}
	defer a.scenarioGate.Unlock()
	a.runMu.Lock()
	defer a.runMu.Unlock()
	a.mu.RLock()
	binding := a.binding
	base := cloneRunSpec(a.runSpec)
	model, effort, mode := a.model, a.effort, a.collaborationMode
	a.mu.RUnlock()
	if binding.Scenarios == nil {
		failure := &ScenarioFailure{Code: "entry_unavailable", Message: "scenario execution is unavailable for this session", EntryID: command.EntryID, Phase: "admission"}
		return ScenarioOutcome{EntryID: command.EntryID, Status: "failed", Failure: failure}, failure
	}
	state := binding.State()
	state.Model, state.Effort, state.CollaborationMode = model, effort, mode
	base.SessionID, base.Model, base.Effort, base.CollaborationMode = state.Session.ID, model, effort, mode
	application, err := NewRuntimeApplication(RuntimeApplicationConfig{Session: binding.Session, Info: state.Session, RunSpec: base, BeforeRun: binding.BeforeRun, AfterRun: binding.AfterRun})
	if err != nil {
		return ScenarioOutcome{EntryID: command.EntryID, Status: "failed"}, err
	}
	command.Arguments = slices.Clone(command.Arguments)
	command.Options = cloneScenarioOptions(command.Options)
	frozen := ScenarioBinding{State: state, Options: cloneScenarioOptions(ScenarioOptions{Model: model, Effort: effort, AllowedTools: base.AllowedTools, MaxTurns: base.MaxTurns, Timeout: base.TaskTimeout}), Run: func(stageCtx context.Context, stage RunCommand, notifications NotificationSink) (RunOutcome, error) {
		stage.CollaborationMode = mode
		return application.RunComplete(stageCtx, stage, notifications)
	}}
	return binding.Scenarios.Invoke(ctx, command, frozen, sink)
}

/* cloneScenarioOptions owns mutable restrictions and bounds at the admission boundary. */
func cloneScenarioOptions(options ScenarioOptions) ScenarioOptions {
	options.AllowedTools = slices.Clone(options.AllowedTools)
	if options.MaxTurns != nil {
		value := *options.MaxTurns
		options.MaxTurns = &value
	}
	if options.Timeout != nil {
		value := *options.Timeout
		options.Timeout = &value
	}
	return options
}
