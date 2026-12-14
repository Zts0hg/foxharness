package agenthost

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/Zts0hg/foxharness/agent"
	"github.com/Zts0hg/foxharness/internal/llmconfig"
	"github.com/Zts0hg/foxharness/internal/mcpintegration"
	"github.com/Zts0hg/foxharness/internal/memory"
	"github.com/Zts0hg/foxharness/internal/packageconfig"
	"github.com/Zts0hg/foxharness/internal/packageloader"
	"github.com/Zts0hg/foxharness/internal/permission"
	foxruntime "github.com/Zts0hg/foxharness/internal/runtime"
	"github.com/Zts0hg/foxharness/internal/scenarioexec"
	"github.com/Zts0hg/foxharness/internal/session"
	"github.com/Zts0hg/foxharness/internal/slash"
	"github.com/Zts0hg/foxharness/internal/tools"
)

/* composition owns fixed host selection and factories; live session lifecycle remains in runtime. */
type composition struct {
	config   agent.Config
	models   map[string]llmconfig.ResolvedConfig
	store    *session.FileStore
	harness  *foxruntime.RuntimeHarness
	stores   *packageconfig.Stores
	packages *packageloader.Owner
	router   *scenarioexec.Router
}

/* newComposition validates configuration before acquiring startup package and runtime resources. */
func newComposition(ctx context.Context, config agent.Config) (*composition, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	config, models, err := resolveConfig(config)
	if err != nil {
		return nil, err
	}
	profile, _ := foxruntime.ResolveProfile(foxruntime.Embedded)
	reserved := strings.Split(profile.Snapshot().ToolCeiling, ",")
	/* Approval evidence trusts answers attributed to these identities even
	 * when an embedded host has no interactive question tool. */
	question := tools.NewAskUserQuestionTool(nil)
	reserved = append(reserved, question.Name())
	reserved = append(reserved, question.Aliases()...)
	if err := packageloader.ValidateHostTools(config.Tools, reserved); err != nil {
		return nil, err
	}
	for _, tool := range config.Tools {
		reserved = append(reserved, tool.Definition.Name)
	}
	stores, err := packageconfig.OpenStores(config.UserHome, config.ProjectRoot)
	if err != nil {
		return nil, err
	}
	router := scenarioexec.NewRouter()
	legacy := slash.NewRegistry(config.WorkDir).WithUserHome(config.UserHome)
	if err := legacy.Load(); err != nil {
		return nil, errors.Join(err, stores.Close())
	}
	var reservedCommands []string
	for _, command := range legacy.All() {
		reservedCommands = append(reservedCommands, command.Name)
		reservedCommands = append(reservedCommands, command.Aliases...)
	}
	owner, err := packageloader.Load(ctx, stores, packageloader.Config{WorkDir: config.WorkDir, ReservedTools: reserved, ReservedCommands: reservedCommands, Callbacks: router.Callbacks()})
	if err != nil {
		return nil, errors.Join(err, stores.Close())
	}
	c := &composition{config: config, models: models, store: session.NewFileStoreWithHome(config.WorkDir, config.UserHome), stores: stores, packages: owner, router: router}
	c.harness, err = foxruntime.NewRuntimeHarness(c.store, c.dependencies())
	if err != nil {
		return nil, errors.Join(err, c.close(context.Background()))
	}
	return c, nil
}

/* newServices creates per-session memory and owns an MCP handle plus a package lease reference. */
func (c *composition) newServices(ctx context.Context, snapshot foxruntime.AgentSessionSnapshot) (foxruntime.SessionServices, error) {
	if snapshot.WorkDir != c.config.WorkDir {
		return nil, fmt.Errorf("session workspace differs from the host workspace")
	}
	if err := memory.NewSessionStore(c.config.WorkDir, snapshot.RootDir).EnsureFiles(); err != nil {
		return nil, err
	}
	mcp, err := mcpintegration.Factory(c.config.UserHome)(ctx, snapshot)
	if err != nil {
		return nil, err
	}
	services, err := c.packages.NewServices(mcp, c.config.Tools)
	if err != nil {
		return nil, errors.Join(err, mcp.Close(context.Background()))
	}
	skills := slash.NewRegistry(c.config.WorkDir).WithUserHome(c.config.UserHome)
	if err := skills.Load(); err != nil {
		return nil, errors.Join(err, services.Close(context.Background()))
	}
	skills.WithFixedSkills(c.packages.Skills())
	resources := &sessionResources{Services: services, permission: permission.NewState(permission.ModeAsk, false), skills: skills}
	skills.OnActivate(resources.activations.record)
	return resources, nil
}

/* sessionResources preserves approvals and skill selection across ordinary run completion. */
type sessionResources struct {
	*packageloader.Services
	permission  *permission.State
	skills      *slash.Registry
	activations skillActivations
}

/* run creates run-local dependency ownership and delegates exactly once to core admission and execution. */
func (c *composition) run(ctx context.Context, s *foxruntime.AgentSession, request agent.RunRequest, observer foxruntime.RunObserver) (foxruntime.RunResult, error) {
	if err := ctx.Err(); err != nil {
		return foxruntime.RunResult{}, err
	}
	if strings.TrimSpace(request.Prompt) == "" {
		return foxruntime.RunResult{}, fmt.Errorf("run prompt is required")
	}
	model, spec, err := c.resolveOptions(request.Options)
	if err != nil {
		return foxruntime.RunResult{}, err
	}
	if s == nil || s.Snapshot().WorkDir != c.config.WorkDir {
		return foxruntime.RunResult{}, fmt.Errorf("session workspace differs from the host workspace")
	}
	spec.Prompt = request.Prompt
	spec.DisplayPrompt = request.DisplayPrompt
	spec.UntrustedPrompt = scenarioexec.InvocationID(ctx) != ""
	spec.SessionID = string(s.Snapshot().ID)
	spec.Observer = observer
	resources := &runResources{model: model}
	return s.Run(context.WithValue(ctx, runResourcesKey{}, resources), spec)
}

/* close releases startup ownership only after every session has released its package references. */
func (c *composition) close(ctx context.Context) error {
	if err := c.packages.Close(); err != nil {
		return err
	}
	return c.stores.Close()
}
