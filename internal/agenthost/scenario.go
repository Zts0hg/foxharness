package agenthost

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/Zts0hg/foxharness/agent"
	"github.com/Zts0hg/foxharness/internal/childruntime"
	"github.com/Zts0hg/foxharness/internal/packageloader"
	"github.com/Zts0hg/foxharness/internal/permission"
	"github.com/Zts0hg/foxharness/internal/provider"
	foxruntime "github.com/Zts0hg/foxharness/internal/runtime"
	"github.com/Zts0hg/foxharness/internal/scenarioexec"
	"github.com/Zts0hg/foxharness/internal/schema"
	"github.com/Zts0hg/foxharness/internal/slash/skilltool"
	"github.com/Zts0hg/foxharness/internal/toolpolicy"
	"github.com/Zts0hg/foxharness/internal/tools"
)

/* dispatcher binds one shared scenario engine to the caller's existing runtime session. */
func (s *embeddedSession) dispatcher() *scenarioexec.Dispatcher {
	c := s.host.composition
	defaults := cloneOptions(s.defaults)
	defaults.MaxTurns = nil
	defaults.Timeout = nil
	return scenarioexec.New(c.resolveEntry, scenarioexec.Binding{
		Router: c.router, SessionID: s.Info().ID, WorkDir: c.config.WorkDir, Options: defaults,
		ResolveOptions: s.resolveScenarioOptions,
		ValidateOptions: func(ctx context.Context, options agent.RunOptions) error {
			_, _, err := c.resolveOptions(options)
			return err
		},
		AuthorizeSkill: s.authorizeSkill, Run: s.runBound, Fork: s.fork, ForkPermissionEnforced: true,
	})
}

/* resolveEntry distinguishes rejected/unavailable package selection from an unknown entry. */
func (c *composition) resolveEntry(id string) (scenarioexec.Entry, error) {
	name, _, _ := strings.Cut(id, ":")
	for _, item := range c.packages.Catalog().Packages {
		if item.Name == name && item.Status != agent.PackageEnabled {
			message := fmt.Sprintf("package %q is unavailable", name)
			if item.Failure != nil {
				message = item.Failure.Message
			}
			return scenarioexec.Entry{}, &agent.Failure{Code: agent.CodeEntryUnavailable, Message: message, EntryID: id, Phase: "selection"}
		}
	}
	entry, ok := c.packages.Entry(id)
	if !ok {
		return scenarioexec.Entry{}, &agent.Failure{Code: agent.CodeUnknownEntry, Message: fmt.Sprintf("scenario entry %q is unknown", id), EntryID: id, Phase: "selection"}
	}
	return scenarioexec.Entry{Info: entry.Info, Options: entry.Options, Instructions: entry.Instructions, Skill: entry.Skill, SkillBytes: entry.SkillBytes, Schema: entry.Schema, Worker: entry.Worker}, nil
}

/* resolveScenarioOptions freezes actual core defaults after entry/caller selection and before worker effects. */
func (s *embeddedSession) resolveScenarioOptions(ctx context.Context, options agent.RunOptions) (agent.RunOptions, error) {
	if err := ctx.Err(); err != nil {
		return agent.RunOptions{}, err
	}
	options = applyDefaults(s.defaults, options)
	c := s.host.composition
	_, spec, err := c.resolveOptions(options)
	if err != nil {
		return agent.RunOptions{}, err
	}
	profile, err := foxruntime.ResolveProfile(foxruntime.Embedded)
	if err != nil {
		return agent.RunOptions{}, err
	}
	profile = profile.WithExternalCapabilities(s.core.Services().Capabilities())
	resolved, err := profile.Resolve(spec)
	if err != nil {
		return agent.RunOptions{}, err
	}
	snapshot := resolved.Snapshot()
	if options.Model == "" {
		options.Model = c.config.DefaultModel
	}
	options.Effort = snapshot.Effort
	options.MaxTurns = &snapshot.MaxTurns
	options.Timeout = &snapshot.TaskTimeout
	options.AllowedTools = resolved.AllowedTools()
	return options, nil
}

/* coordinator supplies existing exact session grants to both core tools and explicit preparation. */
func (s *embeddedSession) coordinator() (*permission.Coordinator, error) {
	resources, ok := s.core.Services().(*sessionResources)
	if !ok {
		return nil, fmt.Errorf("session services are unavailable")
	}
	c := s.host.composition
	return permission.NewCoordinator(permission.Config{State: resources.permission, Workspace: c.config.WorkDir, CWD: c.config.WorkDir, Approver: approvalResponder{responder: c.config.PermissionResponder}}), nil
}

/* authorizeSkill reuses the exact prepared-plan assessment before shell, hooks or child effects. */
func (s *embeddedSession) authorizeSkill(ctx context.Context, request scenarioexec.SkillAssessment) error {
	if len(request.Plan.Commands) == 0 && !request.Plan.Fork {
		return nil
	}
	coordinator, err := s.coordinator()
	if err != nil {
		return err
	}
	work := s.host.composition.config.WorkDir
	assessment, err := skilltool.AssessPreparedPlan(toolpolicy.Context{Workspace: work, CWD: work, Source: string(permission.SourceSkill)}, "scenario "+request.EntryID, request.EntryID, request.Plan, request.ForkPermissionEnforced)
	if err != nil {
		return err
	}
	args, _ := json.Marshal(map[string]any{"entry": request.EntryID, "commands": request.Plan.Commands, "fork": request.Plan.Fork})
	return coordinator.WithSource(permission.SourceSkill).Authorize(tools.WithRunContext(ctx, s.Info().ID, ""), schema.ToolCall{ID: scenarioexec.InvocationID(ctx), Name: "skill", Arguments: args}, assessment)
}

/* fork captures canonical child evidence before the unchanged skill report adapter. */
func (s *embeddedSession) fork(ctx context.Context, request scenarioexec.ForkRequest, observer agent.Observer) (scenarioexec.ForkResult, error) {
	c := s.host.composition
	model, spec, err := c.resolveOptions(request.Options)
	if err != nil {
		return scenarioexec.ForkResult{}, err
	}
	p, err := provider.NewProvider(model)
	if err != nil {
		return scenarioexec.ForkResult{}, err
	}
	coordinator, err := s.coordinator()
	if err != nil {
		return scenarioexec.ForkResult{}, err
	}
	maxTurns := 20
	if spec.MaxTurns != nil {
		maxTurns = *spec.MaxTurns
	}
	result := scenarioexec.ForkResult{}
	observation := childruntime.ChildObservation{Observer: newRunObserver(ctx, observer), Completed: func(internal foxruntime.ChildRunResult, outer error) {
		result.Executed = internal.RunID != ""
		result.Run, _ = mapRunResult(internal.Runtime, outer)
	}}
	runner := childruntime.NewForkRunner(childruntime.Config{Provider: p, WorkDir: c.config.WorkDir, HomeDir: c.config.UserHome, ParentProfile: childruntime.ParentProfile(foxruntime.Embedded), ProviderProtocol: model.Protocol, Model: model.Model, Effort: spec.Effort, Services: s.core.Services(), ParentTools: spec.AllowedTools, Permission: coordinator, MaxTurns: maxTurns}, childruntime.ForkBinding{ParentSessionID: s.Info().ID, DelegationID: request.InvocationID}, observation)
	ctx = packageloader.WithInvocation(ctx, request.InvocationID)
	result.Report, err = runner.Run(ctx, request.Prompt, request.AgentType, spec.AllowedTools)
	return result, err
}
