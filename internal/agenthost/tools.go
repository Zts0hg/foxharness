package agenthost

import (
	"context"
	"fmt"
	"slices"

	"github.com/Zts0hg/foxharness/agent"
	"github.com/Zts0hg/foxharness/internal/childruntime"
	"github.com/Zts0hg/foxharness/internal/mcpintegration"
	"github.com/Zts0hg/foxharness/internal/packageloader"
	"github.com/Zts0hg/foxharness/internal/permission"
	foxruntime "github.com/Zts0hg/foxharness/internal/runtime"
	"github.com/Zts0hg/foxharness/internal/slash"
	"github.com/Zts0hg/foxharness/internal/slash/skilltool"
	"github.com/Zts0hg/foxharness/internal/subagent"
	"github.com/Zts0hg/foxharness/internal/tools"
)

/* toolRegistry mounts all capabilities before policy decoration and the core's frozen execution snapshot. */
func (c *composition) toolRegistry(ctx context.Context, a foxruntime.RunAssembly, r *runResources) (tools.Registry, error) {
	services, ok := a.Services.(*sessionResources)
	if !ok {
		return nil, fmt.Errorf("embedded session resources are unavailable")
	}
	coordinator := permission.NewCoordinator(permission.Config{State: services.permission, Workspace: c.config.WorkDir, CWD: c.config.WorkDir, Approver: approvalResponder{responder: c.config.PermissionResponder}})
	registry := tools.NewRegistry()
	registry.Register(tools.NewReadFileTool(c.config.WorkDir).WithUserHome(c.config.UserHome))
	registry.Register(tools.NewWriteFileTool(c.config.WorkDir).WithUserHome(c.config.UserHome))
	registry.Register(tools.NewBashTool(c.config.WorkDir))
	registry.Register(tools.NewEditFileTool(c.config.WorkDir).WithUserHome(c.config.UserHome))
	registry.Register(tools.NewReadTodoTool(a.Session.RootDir))
	registry.Register(tools.NewUpdateTodoTool(a.Session.RootDir))
	childConfig := childruntime.Config{Provider: r.provider, WorkDir: c.config.WorkDir, HomeDir: c.config.UserHome, ParentProfile: childruntime.ParentProfile(foxruntime.Embedded), ProviderProtocol: r.model.Protocol, Model: r.model.Model, Effort: a.Spec.Effort, Services: a.Services, ParentTools: a.AllowedTools, Permission: coordinator, MaxTurns: a.Spec.MaxTurns}
	registry.Register(subagent.NewTool(childruntime.New(childConfig), string(a.Session.ID)))
	fork := childruntime.NewForkRunner(childConfig, childruntime.ForkBinding{ParentSessionID: string(a.Session.ID), ParentRunID: string(a.Run.RunID)}, childruntime.ChildObservation{})
	executor := slash.NewExecutor(slash.WithWorkDir(c.config.WorkDir), slash.WithForkRunner(fork))
	registry.Register(skilltool.NewSkillTool(services.skills, executor, func() string { return string(a.Session.ID) }))
	if err := mcpintegration.Mount(registry, a.Services); err != nil {
		return nil, err
	}
	if err := packageloader.MountForRun(registry, a.Services, string(a.Session.ID), string(a.Run.RunID)); err != nil {
		return nil, err
	}
	return permission.DecorateRegistry(registry, coordinator), nil
}

/* approvalResponder maps owned public responses into the existing exact-grant permission policy. */
type approvalResponder struct{ responder agent.PermissionResponder }

/* Approve never treats a missing or unsupported response as permission to execute. */
func (a approvalResponder) Approve(ctx context.Context, request permission.ApprovalRequest) (permission.UserDecision, error) {
	if a.responder == nil {
		return permission.UserDecision{}, fmt.Errorf("permission responder is unavailable")
	}
	identity, _ := tools.InvocationContextFrom(ctx)
	r := request.Request
	reason := request.ReviewerFailure
	if reason == "" {
		reason = r.Capabilities.Reason
	}
	response, err := a.responder.Respond(ctx, agent.PermissionRequest{SessionID: identity.SessionID, RunID: identity.RunID, CallID: r.ToolCall.ID, ToolName: r.ToolName, Arguments: slices.Clone(r.ToolCall.Arguments), Action: r.Action, Reason: reason, Risk: string(r.Risk), Source: string(r.Source), WorkDir: r.CWD, Workspace: r.Workspace})
	if err != nil {
		return permission.UserDecision{}, err
	}
	switch response.Decision {
	case agent.PermissionAllowOnce:
		return permission.UserDecision{Kind: permission.UserAllowOnce}, nil
	case agent.PermissionAllowSession:
		return permission.UserDecision{Kind: permission.UserAllowSession}, nil
	case agent.PermissionDeny:
		if response.Feedback != "" {
			return permission.UserDecision{Kind: permission.UserDenyFeedback, Feedback: response.Feedback}, nil
		}
		return permission.UserDecision{Kind: permission.UserDeny}, nil
	default:
		return permission.UserDecision{}, fmt.Errorf("unsupported permission response %q", response.Decision)
	}
}
