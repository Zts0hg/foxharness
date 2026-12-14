package agenthost

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"slices"
	"sync"

	"github.com/Zts0hg/foxharness/internal/compaction"
	"github.com/Zts0hg/foxharness/internal/engine"
	"github.com/Zts0hg/foxharness/internal/llmconfig"
	"github.com/Zts0hg/foxharness/internal/media"
	"github.com/Zts0hg/foxharness/internal/memory"
	"github.com/Zts0hg/foxharness/internal/modelinvoke"
	"github.com/Zts0hg/foxharness/internal/packageloader"
	"github.com/Zts0hg/foxharness/internal/provider"
	"github.com/Zts0hg/foxharness/internal/registryexec"
	foxruntime "github.com/Zts0hg/foxharness/internal/runtime"
	"github.com/Zts0hg/foxharness/internal/runtimecompaction"
	"github.com/Zts0hg/foxharness/internal/runtimejournal"
	"github.com/Zts0hg/foxharness/internal/scenarioexec"
	"github.com/Zts0hg/foxharness/internal/schema"
	"github.com/Zts0hg/foxharness/internal/session"
	"github.com/Zts0hg/foxharness/internal/slash"
	"github.com/Zts0hg/foxharness/internal/slash/skilltool"
	"github.com/Zts0hg/foxharness/internal/todopolicy"
	"github.com/Zts0hg/foxharness/internal/toolresult"
	"github.com/Zts0hg/foxharness/internal/toolruntime"
	"github.com/Zts0hg/foxharness/internal/tools"
	"github.com/Zts0hg/foxharness/internal/turnpolicy"
)

/* runResourcesKey is private context ownership for one admitted run's dependency bundle. */
type runResourcesKey struct{}

/* runResources binds the actual provider, compactor and journals to one immutable model selection. */
type runResources struct {
	once      sync.Once
	err       error
	model     llmconfig.ResolvedConfig
	provider  provider.LLMProvider
	compactor *compaction.Compactor
	journal   *runtimejournal.Journal
}

/* runResourcesFrom returns the current run's private ownership bundle. */
func runResourcesFrom(ctx context.Context) *runResources {
	resources, _ := ctx.Value(runResourcesKey{}).(*runResources)
	return resources
}

/* prepareResources constructs one bundle shared only by factories for the same run. */
func prepareResources(ctx context.Context, assembly foxruntime.RunAssembly) (*runResources, error) {
	r := runResourcesFrom(ctx)
	if r == nil {
		return nil, fmt.Errorf("embedded run dependency binding is missing")
	}
	r.once.Do(func() {
		r.provider, r.err = provider.NewProvider(r.model)
		if r.err != nil {
			return
		}
		config := compaction.DefaultCompactionConfig()
		config.Model = r.model.Model
		config.SessionDir = assembly.Session.RootDir
		config.TranscriptPath = (&session.StoredSession{RootDir: assembly.Session.RootDir}).TranscriptPath()
		r.compactor, r.err = compaction.NewCompactor(r.provider, config)
		if r.err != nil {
			return
		}
		r.journal, r.err = runtimejournal.New(assembly)
	})
	return r, r.err
}

/* dependencies reuses core mechanisms with per-run ownership instead of single-run CLI state. */
func (c *composition) dependencies() foxruntime.HarnessDependencies {
	return foxruntime.HarnessDependencies{
		NewSessionServices: c.newServices,
		NewArtifactJournal: func(ctx context.Context, a foxruntime.RunAssembly) (foxruntime.SessionArtifactJournal, error) {
			r, err := prepareResources(ctx, a)
			if err != nil {
				return nil, err
			}
			return r.journal, nil
		},
		NewTelemetryJournal: func(ctx context.Context, a foxruntime.RunAssembly) (foxruntime.TelemetryJournal, error) {
			r, err := prepareResources(ctx, a)
			if err != nil {
				return nil, err
			}
			return r.journal, nil
		},
		NewModel: func(ctx context.Context, a foxruntime.RunAssembly) (engine.ModelInvoker, error) {
			r, err := prepareResources(ctx, a)
			if err != nil {
				return nil, err
			}
			return r.journal.WrapModel(modelinvoke.New(r.provider, modelinvoke.Config{ResolveImage: media.NewStore(a.Session.RootDir).Resolve, OnSuccess: r.compactor.ResetCircuitBreaker, Streaming: true})), nil
		},
		NewTools: func(ctx context.Context, a foxruntime.RunAssembly) (engine.ToolExecutor, error) {
			r, err := prepareResources(ctx, a)
			if err != nil {
				return nil, err
			}
			registry, err := c.toolRegistry(ctx, a, r)
			if err != nil {
				return nil, err
			}
			services, ok := a.Services.(*sessionResources)
			if !ok {
				return nil, fmt.Errorf("embedded session resources are unavailable")
			}
			capabilities := registryexec.CapabilitiesWithContext(registry, a.AllowedTools, func(ctx context.Context) context.Context {
				return packageloader.WithInvocation(tools.WithRunContext(ctx, string(a.Session.ID), string(a.Run.RunID)), scenarioexec.InvocationID(ctx))
			}, services.activateSkills)
			return r.journal.WrapTools(toolruntime.New(capabilities, toolresult.OSFileSystem{}, filepath.Join(a.Session.RootDir, "tool-results")).WithImageStore(media.NewStore(a.Session.RootDir))), nil
		},
		NewPolicy: func(_ context.Context, a foxruntime.RunAssembly) (engine.TurnPolicy, error) {
			services, ok := a.Services.(*sessionResources)
			if !ok {
				return nil, fmt.Errorf("embedded session resources are unavailable")
			}
			return turnpolicy.New(turnpolicy.Config{Bind: func(context.Context, engine.RunInput) (turnpolicy.Bindings, error) {
				return turnpolicy.Bindings{NextTurn: func(context.Context, int) ([]string, error) {
					notices := services.activations.drain()
					if !slices.Contains(a.AllowedTools, "skill") {
						return nil, nil
					}
					return notices, nil
				}, TODOGate: func(context.Context) (string, error) {
					return todopolicy.CompletionReminder(a.Session.RootDir, slices.Contains(a.AllowedTools, "update_todo")), nil
				}}, nil
			}}), nil
		},
		NewContext: func(ctx context.Context, a foxruntime.RunAssembly) (foxruntime.ContextCollector, foxruntime.ContextCompactor, error) {
			r, err := prepareResources(ctx, a)
			if err != nil {
				return nil, nil, err
			}
			services, ok := a.Services.(*sessionResources)
			if !ok {
				return nil, nil, fmt.Errorf("embedded session resources are unavailable")
			}
			collector := foxruntime.NewPromptCollector(c.config.WorkDir).WithInteractiveAsk(false).WithToolCapabilities(a.AllowedTools).WithSkillList(func() string {
				return skilltool.FormatSkillsWithinBudget(services.skills.ModelInvocable(), r.compactor.ContextWindow())
			})
			memoryPath := memory.NewSessionStore(c.config.WorkDir, a.Session.RootDir).WorkingMemoryPath()
			if slices.Contains(a.AllowedTools, "write_file") || slices.Contains(a.AllowedTools, "edit_file") {
				collector = collector.WithMemory(memoryPath)
			} else {
				collector = collector.WithReadOnlyMemory(memoryPath)
			}
			return collector, runtimecompaction.New(r.compactor), nil
		},
	}
}

/* skillActivations holds session-local model notices until the next core turn. */
type skillActivations struct {
	mu      sync.Mutex
	pending []string
}

/* record queues only effective skills available to model invocation. */
func (a *skillActivations) record(command *slash.Command) {
	if command == nil || !command.IsModelInvocable() {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.pending = append(a.pending, skilltool.FormatActivationReminder(command))
}

/* drain transfers each activation notice once to the running turn policy. */
func (a *skillActivations) drain() []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	result := a.pending
	a.pending = nil
	return result
}

/* activateSkills applies the existing path trigger only after successful file tools. */
func (s *sessionResources) activateSkills(call schema.ToolCall, result schema.ToolResult) {
	if result.IsError {
		return
	}
	switch call.Name {
	case "read_file", "write_file", "edit_file":
	default:
		return
	}
	var arguments struct {
		Path string `json:"path"`
	}
	if json.Unmarshal(call.Arguments, &arguments) == nil && arguments.Path != "" {
		s.skills.CheckConditional(arguments.Path)
	}
}
