package scenarioexec

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"

	"github.com/Zts0hg/foxharness/agent"
	"github.com/Zts0hg/foxharness/internal/packageconfig"
	"github.com/Zts0hg/foxharness/internal/slash"
)

/* Entry is the selected startup generation's immutable executable description. */
type Entry struct {
	/* Info identifies the explicitly published entry. */
	Info agent.EntryInfo
	/* Options supplies supported defaults and tool restrictions. */
	Options *agent.RunOptions
	/* Instructions supplies supplemental task text, never core system policy. */
	Instructions string
	/* Skill carries the resource identity and directory for skill entries. */
	Skill *slash.Command
	/* SkillBytes preserves the original frontmatter, including explicit empty tools. */
	SkillBytes []byte
	/* Schema is the validated immutable argument contract for a worker entry. */
	Schema *packageconfig.CompiledSchema
	/* Worker is the selected generation's host-owned process invocation port. */
	Worker Worker
}

/* SkillAssessment supplies the exact prepared plan and narrowed execution values to host policy. */
type SkillAssessment struct {
	/* EntryID is the selected public identity. */
	EntryID string
	/* Arguments preserves the exact skill arguments, including empty values and boundaries. */
	Arguments []string
	/* Plan is an owned, side-effect-free plan for preparation and fork assessment. */
	Plan slash.ExecutionPlan
	/* Options contains the effective model, budgets and tool intersection. */
	Options agent.RunOptions
	/* ForkPermissionEnforced reports the bound child's nested permission boundary. */
	ForkPermissionEnforced bool
}

/* Binding contains one admitted session's frozen configuration and execution ports. */
type Binding struct {
	/* Router routes worker callbacks to active invocation capabilities for this host. */
	Router *Router
	/* SessionID is the caller's existing session identity. */
	SessionID string
	/* WorkDir is the fixed directory for skill shell preparation and hooks. */
	WorkDir string
	/* Options supplies host defaults and the current capability/budget ceiling. */
	Options agent.RunOptions
	/* ResolveOptions optionally freezes concrete core defaults before effects and worker stage admission. */
	ResolveOptions func(context.Context, agent.RunOptions) (agent.RunOptions, error)
	/* FormalPlan retains the active collaboration restriction before preparation. */
	FormalPlan bool
	/* ValidateOptions validates configured models, effort and profile restrictions before effects. */
	ValidateOptions func(context.Context, agent.RunOptions) error
	/* AuthorizeSkill applies existing host permission assessment to the frozen plan. A missing port denies execution. */
	AuthorizeSkill func(context.Context, SkillAssessment) error
	/* Run executes one core stage without reacquiring the caller's outer operation admission. */
	Run func(context.Context, agent.RunRequest, agent.Observer) (agent.RunResult, error)
	/* Fork executes one child and returns evidence captured before legacy report adaptation. */
	Fork func(context.Context, ForkRequest, agent.Observer) (ForkResult, error)
	/* ForkPermissionEnforced reports whether Fork preserves nested permission enforcement. */
	ForkPermissionEnforced bool
}

/* ForkRequest narrows a frozen child binding without requesting another parent run. */
type ForkRequest struct {
	/* InvocationID attributes child work to this scenario. */
	InvocationID string
	/* Prompt is the prepared task with supplemental instructions. */
	Prompt string
	/* AgentType is the skill's frozen child agent selector. */
	AgentType string
	/* Options contains the exact inherited run restrictions. */
	Options agent.RunOptions
}

/* ForkResult preserves both the canonical child run and the existing textual report. */
type ForkResult struct {
	/* Executed indicates that the child runtime was actually entered. */
	Executed bool
	/* Run retains all known canonical evidence without fabricating missing IDs. */
	Run agent.RunResult
	/* Report is the unchanged legacy child success/failure presentation. */
	Report string
}

/* Resolver selects only an explicit catalog entry and returns typed unavailability failures. */
type Resolver func(string) (Entry, error)

/* Dispatcher is a reusable immutable assembly; invocation state is never shared. */
type Dispatcher struct {
	resolve Resolver
	binding Binding
}

/* New freezes host options; outer session admission remains the caller's responsibility. */
func New(resolve Resolver, binding Binding) *Dispatcher {
	binding.Options = cloneOptions(binding.Options)
	return &Dispatcher{resolve: resolve, binding: binding}
}

/* WithoutInvocation masks a prior callback's attribution and hook observer for a new public operation. */
func WithoutInvocation(ctx context.Context) context.Context {
	return slash.WithHookObserver(context.WithValue(ctx, invocationKey{}, ""), nil)
}

/* Invoke validates an explicit entry and returns executed core evidence with any failure. */
func (d *Dispatcher) Invoke(ctx context.Context, request agent.ScenarioRequest, observer agent.Observer) (agent.ScenarioResult, error) {
	i := &invocation{binding: d.binding, observer: observer, result: agent.ScenarioResult{InvocationID: rand.Text(), EntryID: request.EntryID, Status: agent.StatusFailed}}
	ctx = context.WithValue(ctx, invocationKey{}, i.result.InvocationID)
	i.emit(ctx, agent.Event{Kind: agent.EventInvocationStarted})
	if err := ctx.Err(); err != nil {
		return i.finish(ctx, err)
	}
	if request.EntryID == "" || d.resolve == nil {
		return i.finish(ctx, &agent.Failure{Code: agent.CodeUnknownEntry, Message: "an explicit scenario entry is required"})
	}
	entry, err := d.resolve(request.EntryID)
	if err != nil {
		return i.finish(ctx, err)
	}
	if entry.Info.ID != request.EntryID {
		return i.finish(ctx, &agent.Failure{Code: agent.CodeUnknownEntry, Message: "resolver did not return the selected scenario entry"})
	}
	request.Options = cloneOptions(request.Options)
	if entry.Options != nil {
		value := cloneOptions(*entry.Options)
		entry.Options = &value
	}
	switch entry.Info.Kind {
	case agent.EntrySkill:
		err = i.executeSkill(ctx, entry, request)
	case agent.EntryWorker:
		err = i.executeWorkflow(ctx, entry, request)
	default:
		err = &agent.Failure{Code: agent.CodeEntryUnavailable, Message: "scenario entry has no supported execution binding"}
	}
	return i.finish(ctx, err)
}

/* fail annotates a local error without losing its typed classification or underlying cause. */
func (i *invocation) fail(err error, code agent.ErrorCode, phase string) *agent.Failure {
	failure := &agent.Failure{Code: code, Message: err.Error(), Cause: err, Phase: phase}
	var typed *agent.Failure
	if errors.As(err, &typed) {
		*failure = *typed
		failure.Cause = err
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		failure.Code = agent.CodeCancelled
	}
	if failure.Phase == "" {
		failure.Phase = phase
	}
	failure.InvocationID, failure.EntryID = i.result.InvocationID, i.result.EntryID
	if failure.SessionID == "" {
		failure.SessionID = i.binding.SessionID
	}
	return failure
}

/* finish retains every executed stage and prevents supplemental output from hiding failures. */
func (i *invocation) finish(ctx context.Context, err error) (agent.ScenarioResult, error) {
	if err == nil {
		err = ctx.Err()
	}
	if err == nil {
		for _, run := range i.result.Runs {
			if run.Status == agent.StatusSucceeded {
				continue
			}
			if run.Failure != nil {
				err = run.Failure
			} else {
				code := agent.CodeExecutionFailed
				if run.Status == agent.StatusCancelled {
					code = agent.CodeCancelled
				}
				err = &agent.Failure{Code: code, Message: fmt.Sprintf("core stage %q completed with status %q", run.RunID, run.Status), SessionID: run.SessionID, RunID: run.RunID}
			}
			break
		}
	}
	i.result.Status = agent.StatusSucceeded
	if err != nil {
		i.result.Failure = i.fail(err, agent.CodeExecutionFailed, "scenario")
		i.result.Status = agent.StatusFailed
		if i.result.Failure.Code == agent.CodeCancelled {
			i.result.Status = agent.StatusCancelled
		}
		err = i.result.Failure
	}
	i.emit(ctx, agent.Event{Kind: agent.EventInvocationCompleted, Failure: i.result.Failure})
	return i.result, err
}
