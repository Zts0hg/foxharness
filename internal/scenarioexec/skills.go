package scenarioexec

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/Zts0hg/foxharness/agent"
	"github.com/Zts0hg/foxharness/internal/slash"
)

/* skillArguments rejects non-string values, including JSON null, before preparation. */
func skillArguments(raw json.RawMessage) ([]string, error) {
	if len(raw) > 1<<20 || !json.Valid(raw) || len(bytes.TrimSpace(raw)) == 0 || bytes.TrimSpace(raw)[0] != '[' {
		return nil, fmt.Errorf("skill arguments must be a JSON string array of at most 1 MiB")
	}
	var values []json.RawMessage
	if err := json.Unmarshal(raw, &values); err != nil {
		return nil, err
	}
	result := make([]string, len(values))
	for index, value := range values {
		value = bytes.TrimSpace(value)
		if len(value) == 0 || value[0] != '"' {
			return nil, fmt.Errorf("skill argument %d must be a string", index)
		}
		if err := json.Unmarshal(value, &result[index]); err != nil {
			return nil, err
		}
	}
	return result, nil
}

/* PermissionDetails derives the visible action and exact grant identity from the same prepared plan. */
func (s SkillAssessment) PermissionDetails() (string, json.RawMessage, error) {
	action := fmt.Sprintf("scenario %s arguments=%q", s.EntryID, s.Arguments)
	if s.Plan.Fork {
		action += " (fork)"
	}
	if len(s.Plan.Commands) > 0 {
		action += fmt.Sprintf("; planned commands=%q", s.Plan.Commands)
	}
	args, err := json.Marshal(map[string]any{
		"entry": s.EntryID, "arguments": s.Arguments, "commands": s.Plan.Commands, "fork": s.Plan.Fork,
	})
	return action, args, err
}

/* executeSkill uses the same assessed structured plan for preparation and actual execution. */
func (i *invocation) executeSkill(ctx context.Context, entry Entry, request agent.ScenarioRequest) error {
	args, err := skillArguments(request.Arguments)
	if err != nil {
		return i.fail(err, agent.CodeInvalidArguments, "arguments")
	}
	if entry.Skill == nil || len(entry.SkillBytes) == 0 {
		return i.fail(fmt.Errorf("skill resource is unavailable"), agent.CodeEntryUnavailable, "preparation")
	}
	command := *entry.Skill
	command.Frontmatter, command.Content, err = slash.ParseStructuredFrontmatter(slices.Clone(entry.SkillBytes))
	if err != nil {
		return i.fail(err, agent.CodeInvalidArguments, "preparation")
	}
	bridge := &skillFork{invocation: i, entry: entry}
	executor := slash.NewExecutor(slash.WithWorkDir(i.binding.WorkDir), slash.WithForkRunner(bridge))
	plan, err := executor.PlanArguments(&command, args, i.binding.SessionID)
	if err != nil {
		return i.fail(err, agent.CodeInvalidArguments, "preparation")
	}
	if plan.Fork && i.binding.Fork == nil || !plan.Fork && i.binding.Run == nil {
		return i.fail(fmt.Errorf("bound scenario execution is unavailable"), agent.CodeEntryUnavailable, "preparation")
	}
	if err := i.validateSkillTask(entry.Instructions, plan.Template); err != nil {
		return err
	}
	options, err := effectiveOptions(i.binding.Options, entry.Options, request.Options, plan.AllowedTools, plan.Effort)
	if err == nil && i.binding.ResolveOptions != nil {
		options, err = i.binding.ResolveOptions(ctx, cloneOptions(options))
	}
	if err != nil {
		return i.fail(err, agent.CodeInvalidArguments, "options")
	}
	if i.binding.ValidateOptions == nil {
		return i.fail(fmt.Errorf("scenario option validation is unavailable"), agent.CodeInvalidConfiguration, "options")
	}
	if err := i.binding.ValidateOptions(ctx, cloneOptions(options)); err != nil {
		return i.fail(err, agent.CodeInvalidArguments, "options")
	}
	if i.binding.FormalPlan && (plan.Fork || len(plan.Commands) > 0) {
		return i.fail(fmt.Errorf("skill shell preparation, hooks and fork execution are unavailable in Formal Plan mode"), agent.CodePermissionDenied, "preparation")
	}
	if i.binding.AuthorizeSkill == nil {
		return i.fail(fmt.Errorf("skill permission assessment is unavailable"), agent.CodePermissionDenied, "preparation")
	}
	if options.Timeout != nil {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, *options.Timeout)
		defer cancel()
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	assessment := SkillAssessment{EntryID: entry.Info.ID, Arguments: args, Plan: copyPlan(plan), Options: cloneOptions(options), ForkPermissionEnforced: bridge.PermissionEnforced()}
	approvalErr := i.binding.AuthorizeSkill(ctx, assessment)
	if err := ctx.Err(); err != nil {
		return i.fail(err, agent.CodeCancelled, "preparation")
	}
	if approvalErr != nil {
		return i.fail(approvalErr, agent.CodePermissionDenied, "preparation")
	}
	ctx = slash.WithHookObserver(ctx, func(d slash.HookDiagnostic) {
		i.result.Warnings = append(i.result.Warnings, agent.Warning{Source: "skill_hook", Operation: entry.Info.ID, Phase: d.Phase, Message: d.Err.Error()})
	})
	plan.AllowedTools = slices.Clone(options.AllowedTools)
	bridge.options = cloneOptions(options)
	prepared, err := executor.ExecutePrepared(ctx, plan)
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if prepared.Fork {
		return nil
	}
	if err := i.validateSkillTask(entry.Instructions, prepared.Content); err != nil {
		return err
	}
	i.emit(ctx, agent.Event{Kind: agent.EventStageStarted})
	result, runErr := i.binding.Run(ctx, agent.RunRequest{Prompt: supplement(entry.Instructions, prepared.Content), Options: cloneOptions(options)}, agent.ObserverFunc(i.emit))
	if result.RunID != "" {
		i.retainRun(result)
	}
	i.emit(ctx, agent.Event{Kind: agent.EventStageCompleted, SessionID: result.SessionID, RunID: result.RunID, Failure: result.Failure})
	if prepared.AfterHook != nil {
		prepared.AfterHook(ctx)
	}
	if runErr == nil {
		return ctx.Err()
	}
	return runErr
}

/*
validateSkillTask rejects an empty task before approval and checks it again
after shell expansion, which may replace the entire template with empty output.
*/
func (i *invocation) validateSkillTask(instructions, task string) error {
	if strings.TrimSpace(task) == "" && strings.TrimSpace(instructions) == "" {
		return i.fail(fmt.Errorf("skill prompt is empty after expansion"), agent.CodeInvalidArguments, "preparation")
	}
	return nil
}

/* copyPlan prevents permission assessment from modifying the actual execution plan. */
func copyPlan(plan slash.ExecutionPlan) slash.ExecutionPlan {
	plan.Commands = slices.Clone(plan.Commands)
	plan.AllowedTools = slices.Clone(plan.AllowedTools)
	if plan.Hooks != nil {
		value := *plan.Hooks
		plan.Hooks = &value
	}
	return plan
}

/* supplement places package instructions in ordinary task context, never in system policy. */
func supplement(instructions, prompt string) string {
	if instructions == "" {
		return prompt
	}
	return "Scenario instructions:\n" + instructions + "\n\nTask:\n" + prompt
}

/* skillFork adapts the bound canonical child port to the existing skill pipeline. */
type skillFork struct {
	invocation *invocation
	entry      Entry
	options    agent.RunOptions
}

/* PermissionEnforced reports only the actual bound child capability. */
func (f *skillFork) PermissionEnforced() bool {
	return f.invocation.binding.Fork != nil && f.invocation.binding.ForkPermissionEnforced
}

/* Run executes at most one child and retains its canonical evidence before returning its report. */
func (f *skillFork) Run(ctx context.Context, prompt, agentType string, tools []string) (string, error) {
	i := f.invocation
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if i.binding.Fork == nil {
		return "", &agent.Failure{Code: agent.CodeEntryUnavailable, Message: "bound child runner is unavailable"}
	}
	if err := i.validateSkillTask(f.entry.Instructions, prompt); err != nil {
		return "", err
	}
	options := cloneOptions(f.options)
	options.AllowedTools = intersectTools(options.AllowedTools, tools)
	i.emit(ctx, agent.Event{Kind: agent.EventStageStarted})
	result, err := i.binding.Fork(ctx, ForkRequest{InvocationID: i.result.InvocationID, Prompt: supplement(f.entry.Instructions, prompt), AgentType: agentType, Options: options}, agent.ObserverFunc(i.emit))
	if result.Executed {
		i.retainRun(result.Run)
	}
	i.emit(ctx, agent.Event{Kind: agent.EventStageCompleted, SessionID: result.Run.SessionID, RunID: result.Run.RunID, Failure: result.Run.Failure})
	return result.Report, err
}
