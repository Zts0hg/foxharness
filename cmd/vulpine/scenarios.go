package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/Zts0hg/vulpine/agent"
	"github.com/Zts0hg/vulpine/internal/app"
	"github.com/Zts0hg/vulpine/internal/childruntime"
	"github.com/Zts0hg/vulpine/internal/collaboration"
	"github.com/Zts0hg/vulpine/internal/effort"
	"github.com/Zts0hg/vulpine/internal/mcpintegration"
	"github.com/Zts0hg/vulpine/internal/packageconfig"
	"github.com/Zts0hg/vulpine/internal/packageloader"
	"github.com/Zts0hg/vulpine/internal/permission"
	"github.com/Zts0hg/vulpine/internal/provider"
	vulpineruntime "github.com/Zts0hg/vulpine/internal/runtime"
	"github.com/Zts0hg/vulpine/internal/scenarioexec"
	"github.com/Zts0hg/vulpine/internal/schema"
	"github.com/Zts0hg/vulpine/internal/slash/skilltool"
	"github.com/Zts0hg/vulpine/internal/toolpolicy"
	"github.com/Zts0hg/vulpine/internal/tools"
	"github.com/Zts0hg/vulpine/internal/tui"
)

/* tuiScenarioAdapter binds the shared dispatcher to one existing interactive core session. */
type tuiScenarioAdapter struct {
	composition *tuiRuntimeComposition
	session     *vulpineruntime.AgentSession
}

/* scenarioPermissionKey carries an invocation's frozen permission view through existing stage factories. */
type scenarioPermissionKey struct{}

/* scenarioPermissionSelection receives the resolved entry model before any stage starts. */
type scenarioPermissionSelection struct{ coordinator *permission.Coordinator }

/* scenarioPermissions selects only an explicit invocation view, preserving ordinary-run behavior. */
func scenarioPermissions(ctx context.Context, fallback *permission.Coordinator) *permission.Coordinator {
	if selected, ok := ctx.Value(scenarioPermissionKey{}).(*scenarioPermissionSelection); ok {
		return selected.coordinator
	}
	return fallback
}

/* initializePackages freezes startup selections after existing standalone command discovery. */
func (c *tuiRuntimeComposition) initializePackages(ctx context.Context) error {
	projectRoot, err := packageconfig.ResolveProjectRoot(c.workDir, "")
	if err != nil {
		return err
	}
	stores, err := packageconfig.OpenStores(c.store.HomeDir(), projectRoot)
	if err != nil {
		return err
	}
	router := scenarioexec.NewRouter()
	reserved := tui.BuiltinCommandNames()
	for _, command := range c.registry.All() {
		reserved = append(reserved, command.Name)
		reserved = append(reserved, command.Aliases...)
	}
	profile, _ := vulpineruntime.ResolveProfile(vulpineruntime.TUIInteractive)
	owner, err := packageloader.Load(ctx, stores, packageloader.Config{WorkDir: c.workDir, ReservedCommands: reserved, ReservedTools: strings.Split(profile.Snapshot().ToolCeiling, ","), Callbacks: router.Callbacks()})
	if err != nil {
		return errors.Join(err, stores.Close())
	}
	c.packageStores, c.packages, c.scenarioRouter = stores, owner, router
	c.registry.WithFixedSkills(owner.Skills())
	return nil
}

/* closePackages releases shared ownership only after all core sessions release their references. */
func (c *tuiRuntimeComposition) closePackages() error {
	if c.packages == nil {
		return nil
	}
	if err := c.packages.Close(); err != nil {
		return err
	}
	return c.packageStores.Close()
}

/* newSessionServices retains actual MCP ownership and the fixed package generation reference. */
func (c *tuiRuntimeComposition) newSessionServices(ctx context.Context, snapshot vulpineruntime.AgentSessionSnapshot) (vulpineruntime.SessionServices, error) {
	mcp, err := mcpintegration.Factory(c.store.HomeDir())(ctx, snapshot)
	if err != nil {
		return nil, err
	}
	services, err := c.packages.NewServices(mcp, nil)
	if err != nil {
		return nil, errors.Join(err, mcp.Close(context.Background()))
	}
	return services, nil
}

/* Catalog returns enabled entries plus visible package availability from this host. */
func (a *tuiScenarioAdapter) Catalog() app.ScenarioCatalog {
	catalog := a.composition.packages.Catalog()
	result := app.ScenarioCatalog{}
	for _, entry := range catalog.Entries {
		result.Entries = append(result.Entries, app.ScenarioEntry{ID: entry.ID, Package: entry.Package, Name: entry.Name, Kind: string(entry.Kind), Description: entry.Description, ArgumentsSchema: append(json.RawMessage(nil), entry.ArgumentsSchema...)})
	}
	for _, item := range catalog.Packages {
		row := app.PackageState{Name: item.Name, Version: item.Version, Scope: string(item.Scope), SourceKind: string(item.Source.Kind), Path: item.Source.Path, URL: item.Source.URL, RequestedRevision: item.Source.RequestedRevision, ResolvedRevision: item.Source.ResolvedRevision, ActiveGeneration: item.Generation, Status: string(item.Status)}
		if item.Failure != nil {
			row.Reason = item.Failure.Message
		}
		result.Packages = append(result.Packages, row)
	}
	return result
}

/* resolveEntry refuses rejected package selections without falling through to legacy commands. */
func (a *tuiScenarioAdapter) resolveEntry(id string) (scenarioexec.Entry, error) {
	name, _, _ := strings.Cut(id, ":")
	for _, item := range a.composition.packages.Catalog().Packages {
		if item.Name == name && item.Status != agent.PackageEnabled {
			message := "package is unavailable"
			if item.Failure != nil {
				message = item.Failure.Message
			}
			return scenarioexec.Entry{}, &agent.Failure{Code: agent.CodeEntryUnavailable, Message: message, EntryID: id}
		}
	}
	entry, ok := a.composition.packages.Entry(id)
	if !ok {
		return scenarioexec.Entry{}, &agent.Failure{Code: agent.CodeUnknownEntry, Message: fmt.Sprintf("scenario entry %q is unknown", id), EntryID: id}
	}
	return scenarioexec.Entry{Info: entry.Info, Options: entry.Options, Instructions: entry.Instructions, Skill: entry.Skill, SkillBytes: entry.SkillBytes, Schema: entry.Schema, Worker: entry.Worker}, nil
}

/* Invoke freezes permission and model-dependent collaborators before dispatch emits any observation. */
func (a *tuiScenarioAdapter) Invoke(ctx context.Context, command app.ScenarioCommand, bound app.ScenarioBinding, sink app.ScenarioSink) (app.ScenarioOutcome, error) {
	c := a.composition
	var permissions *permission.Coordinator
	frozenPermissions := c.permissions.FreezeMode(nil)
	selection := &scenarioPermissionSelection{coordinator: frozenPermissions}
	stagePaths := map[string]app.RunOutcome{}
	resolve := func(ctx context.Context, options agent.RunOptions) (agent.RunOptions, error) {
		if err := ctx.Err(); err != nil {
			return agent.RunOptions{}, err
		}
		if options.Model == "" {
			options.Model = bound.Options.Model
		}
		model, err := c.providerFor(options.Model)
		if err != nil {
			return agent.RunOptions{}, err
		}
		reasoning, err := effort.Validate(c.launchConfig().ResolvedLLM.Protocol, options.Effort)
		if err != nil {
			return agent.RunOptions{}, err
		}
		options.Effort = reasoning
		formal := collaboration.Normalize(collaboration.Mode(bound.State.CollaborationMode)) == collaboration.ModeFormalPlan
		if formal && options.AllowedTools != nil {
			if len(options.AllowedTools) == 0 {
				return agent.RunOptions{}, fmt.Errorf("restricted Formal Plan scenario is missing required lifecycle tools: %s", strings.Join(formalPlanRequiredTools, ", "))
			}
			if err := c.validateFormalPlanAllowedTools(app.RunCommand{AllowedTools: options.AllowedTools, CollaborationMode: bound.State.CollaborationMode}); err != nil {
				return agent.RunOptions{}, err
			}
		}
		profile, _ := vulpineruntime.ResolveProfile(vulpineruntime.TUIInteractive)
		profile = profile.WithExternalCapabilities(a.session.Services().Capabilities())
		if formal {
			profile = profile.WithExternalCapabilities([]vulpineruntime.ExternalCapability{{Name: "submit_plan"}})
		}
		/* Scenario deadlines are enforced through the invocation and stage
		 * contexts. Ordinary interactive runs have no profile timeout override. */
		resolved, err := profile.Resolve(vulpineruntime.RunSpec{Model: options.Model, Effort: options.Effort, AllowedTools: options.AllowedTools, MaxTurns: options.MaxTurns, CollaborationMode: bound.State.CollaborationMode})
		if err != nil {
			return agent.RunOptions{}, err
		}
		selected := resolved.Snapshot()
		options.AllowedTools = resolved.AllowedTools()
		options.Effort = selected.Effort
		if selected.MaxTurns > 0 {
			options.MaxTurns = &selected.MaxTurns
		}
		reviewer := permission.NewProviderReviewer(func() provider.LLMProvider { return model })
		reviewer.OnRetry = c.permissionReviewRetry
		permissions = frozenPermissions.FreezeMode(reviewer)
		selection.coordinator = permissions
		return options, nil
	}
	/* Freeze the permission mode before invocation-start observers can change future defaults. */
	permissions = frozenPermissions
	base := scenarioOptions(bound.Options)
	/* The TUI flag uses zero for unlimited. The scenario contract represents
	 * an absent host ceiling with nil and rejects explicit nonpositive limits. */
	if base.MaxTurns != nil && *base.MaxTurns == 0 {
		base.MaxTurns = nil
	}
	ctx = context.WithValue(ctx, scenarioPermissionKey{}, selection)
	dispatcher := scenarioexec.New(a.resolveEntry, scenarioexec.Binding{Router: c.scenarioRouter, SessionID: bound.State.Session.ID, WorkDir: c.workDir, Options: base, FormalPlan: collaboration.Normalize(collaboration.Mode(bound.State.CollaborationMode)) == collaboration.ModeFormalPlan, ResolveOptions: resolve, ValidateOptions: func(ctx context.Context, options agent.RunOptions) error { _, err := resolve(ctx, options); return err }, AuthorizeSkill: func(ctx context.Context, request scenarioexec.SkillAssessment) error {
		if len(request.Plan.Commands) == 0 && !request.Plan.Fork {
			return nil
		}
		action, arguments, err := request.PermissionDetails()
		if err != nil {
			return err
		}
		assessment, err := skilltool.AssessPreparedPlan(toolpolicy.Context{Workspace: c.workDir, CWD: c.workDir, Source: string(permission.SourceSkill)}, action, request.EntryID, request.Plan, request.ForkPermissionEnforced)
		if err != nil {
			return err
		}
		resource, err := c.resource(a.session.Snapshot().ID)
		if err != nil {
			return err
		}
		evidence := c.permissionEvidence(resource.stored, vulpineruntime.RunSnapshot{})
		call := schema.ToolCall{ID: scenarioexec.InvocationID(ctx), Name: "skill", Arguments: arguments}
		return permissions.WithSource(permission.SourceSkill).AuthorizeWithEvidence(tools.WithRunContext(ctx, bound.State.Session.ID, ""), call, evidence, assessment)
	}, Run: func(ctx context.Context, request agent.RunRequest, observer agent.Observer) (agent.RunResult, error) {
		if strings.TrimSpace(request.DisplayPrompt) == "" {
			request.DisplayPrompt = tui.ScenarioDisplayPrompt(command, len(stagePaths)+1)
		}
		if request.Options.Timeout != nil {
			var cancel context.CancelFunc
			ctx, cancel = context.WithTimeout(ctx, *request.Options.Timeout)
			defer cancel()
		}
		result, err := bound.Run(ctx, app.RunCommand{Prompt: request.Prompt, DisplayPrompt: request.DisplayPrompt, UntrustedPrompt: true, Model: request.Options.Model, Effort: request.Options.Effort, AllowedTools: request.Options.AllowedTools, MaxTurns: request.Options.MaxTurns}, scenarioNotificationSink{observer: observer})
		if result.RunID != "" {
			stagePaths[result.RunID] = result
		}
		return scenarioRunResult(result, err)
	}, ForkPermissionEnforced: c.config.NewChildRunner != nil, Fork: func(ctx context.Context, request scenarioexec.ForkRequest, observer agent.Observer) (scenarioexec.ForkResult, error) {
		return a.fork(ctx, request, observer, permissions)
	}})
	result, err := dispatcher.Invoke(ctx, agent.ScenarioRequest{EntryID: command.EntryID, Arguments: command.Arguments, Options: scenarioOptions(command.Options)}, scenarioObserver(sink))
	outcome := app.ScenarioOutcome{InvocationID: result.InvocationID, EntryID: result.EntryID, Status: string(result.Status), Output: append(json.RawMessage(nil), result.Output...), Failure: scenarioFailure(result.Failure)}
	for _, run := range result.Runs {
		stage := scenarioStageOutcome(run)
		if original, ok := stagePaths[run.RunID]; ok {
			stage.Run.MetricsPath, stage.Run.TracePath = original.MetricsPath, original.TracePath
		}
		outcome.Runs = append(outcome.Runs, stage)
	}
	for _, warning := range result.Warnings {
		outcome.Warnings = append(outcome.Warnings, app.Warning{Sink: warning.Source, Operation: warning.Operation, Error: warning.Message})
	}
	if err != nil && outcome.Failure != nil {
		return outcome, outcome.Failure
	}
	return outcome, err
}

/* fork captures the actual child runtime result before the legacy report projection. */
func (a *tuiScenarioAdapter) fork(ctx context.Context, request scenarioexec.ForkRequest, observer agent.Observer, permissions *permission.Coordinator) (scenarioexec.ForkResult, error) {
	c := a.composition
	if c.config.NewChildRunner == nil {
		return scenarioexec.ForkResult{}, &agent.Failure{Code: agent.CodeEntryUnavailable, Message: "child execution is unavailable"}
	}
	model, err := c.providerFor(request.Options.Model)
	if err != nil {
		return scenarioexec.ForkResult{}, err
	}
	resource, err := c.resource(a.session.Snapshot().ID)
	if err != nil {
		return scenarioexec.ForkResult{}, err
	}
	maxTurns := 0
	if request.Options.MaxTurns != nil {
		maxTurns = *request.Options.MaxTurns
	}
	child := c.config.NewChildRunner(childruntime.Config{Services: a.session.Services(), ParentTools: request.Options.AllowedTools, Provider: model, WorkDir: c.workDir, HomeDir: c.store.HomeDir(), ParentProfile: childruntime.ParentProfile(vulpineruntime.TUIInteractive), ProviderProtocol: c.launchConfig().ResolvedLLM.Protocol, Model: request.Options.Model, Effort: request.Options.Effort, Permission: permissions, ParentEvidence: c.permissionEvidence(resource.stored, vulpineruntime.RunSnapshot{}), MaxTurns: maxTurns})
	result := scenarioexec.ForkResult{}
	ctx = childruntime.WithChildObservation(ctx, childruntime.ChildObservation{Observer: app.NewRuntimeNotificationObserver(scenarioNotificationSink{observer: observer}), Completed: func(core vulpineruntime.ChildRunResult, outer error) {
		result.Executed = core.RunID != ""
		result.Run, _ = scenarioRunResult(app.MapRuntimeRunResult(core.Runtime), outer)
	}})
	ctx = tools.WithRunContext(ctx, string(a.session.Snapshot().ID), "")
	/* The existing adapter preserves report/error handling and one child execution. */
	runner := &runtimeForkRunner{runner: child, parentSessionID: string(a.session.Snapshot().ID), delegationID: request.InvocationID}
	ctx = packageloader.WithInvocation(ctx, request.InvocationID)
	result.Report, err = runner.Run(ctx, request.Prompt, request.AgentType, request.Options.AllowedTools)
	return result, err
}
