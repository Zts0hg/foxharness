package packageloader

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/Zts0hg/foxharness/agent"
	"github.com/Zts0hg/foxharness/extension"
	"github.com/Zts0hg/foxharness/internal/packageconfig"
	foxruntime "github.com/Zts0hg/foxharness/internal/runtime"
	"github.com/Zts0hg/foxharness/internal/schema"
	"github.com/Zts0hg/foxharness/internal/toolpolicy"
	"github.com/Zts0hg/foxharness/internal/toolprotocol"
	"github.com/Zts0hg/foxharness/internal/tools"
)

/* invocationKey carries optional scenario attribution without granting core execution. */
type invocationKey struct{}

/* WithInvocation attributes tools executed by a bound core stage to its scenario. */
func WithInvocation(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, invocationKey{}, id)
}

/* Mount adds package tools only when session services explicitly provide them. */
func Mount(registry tools.Registry, services foxruntime.SessionServices) error {
	if provider, ok := services.(interface{ MountPackageTools(tools.Registry) error }); ok {
		return provider.MountPackageTools(registry)
	}
	return nil
}

/* MountForRun binds new tool callbacks to the actual owning runtime assembly. */
func MountForRun(registry tools.Registry, services foxruntime.SessionServices, sessionID, runID string) error {
	if provider, ok := services.(interface {
		MountPackageToolsForRun(tools.Registry, string, string) error
	}); ok {
		return provider.MountPackageToolsForRun(registry, sessionID, runID)
	}
	return Mount(registry, services)
}

/* toolCapability binds one declared tool to its validator and owning service view. */
type toolCapability struct {
	registration     agent.ToolRegistration
	validator        *packageconfig.CompiledSchema
	services         *Services
	sessionID, runID string
}

var hostToolName = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

/* ValidateHostTools rejects invalid or conflicting host callbacks before startup effects. */
func ValidateHostTools(registrations []agent.ToolRegistration, reserved []string) error {
	names := make(map[string]bool, len(reserved)+len(registrations))
	for _, name := range reserved {
		names[name] = true
	}
	for _, registration := range registrations {
		name := registration.Definition.Name
		if names[name] {
			return fmt.Errorf("host tool %q conflicts with an existing capability", name)
		}
		if _, err := compileTool(registration); err != nil {
			return err
		}
		names[name] = true
	}
	return nil
}

/* compileTool validates host registration before it can be advertised or mounted. */
func compileTool(registration agent.ToolRegistration) (*packageconfig.CompiledSchema, error) {
	if !hostToolName.MatchString(registration.Definition.Name) || registration.Execute == nil {
		return nil, fmt.Errorf("tool %q needs a provider-safe name and implementation", registration.Definition.Name)
	}
	compiled, err := packageconfig.CompileSchema(registration.Definition.InputSchema)
	if err != nil {
		return nil, fmt.Errorf("tool %q: %w", registration.Definition.Name, err)
	}
	return compiled, nil
}

/* MountPackageTools validates every effective identity before mutating the registry. */
func (s *Services) MountPackageTools(registry tools.Registry) error {
	return s.MountPackageToolsForRun(registry, "", "")
}

/* MountPackageToolsForRun confines callback correlation without changing legacy tool contexts. */
func (s *Services) MountPackageToolsForRun(registry tools.Registry, sessionID, runID string) error {
	if (sessionID == "") != (runID == "") {
		return fmt.Errorf("tool mounting requires both session and run identities")
	}
	s.group.mu.Lock()
	defer s.group.mu.Unlock()
	if s.invalid != nil {
		return s.invalid
	}
	if s.closed {
		return fmt.Errorf("session services are closed")
	}
	var additions []*toolCapability
	for _, item := range s.group.owner.packages {
		if item.info.Status != agent.PackageEnabled {
			continue
		}
		for _, declaration := range item.manifest.Tools {
			registration := agent.ToolRegistration{Definition: agent.ToolDefinition{Name: packageconfig.ToolExecutionName(item.info.Name, declaration.Name), Description: declaration.Description, InputSchema: append(json.RawMessage(nil), declaration.InputSchema...)}}
			registration.Execute = func(ctx context.Context, call agent.ToolCall) (agent.ToolResult, error) {
				return item.worker.Execute(ctx, extension.Execution{ExecutionID: rand.Text(), Tool: declaration.Name, Call: call})
			}
			validator, err := compileTool(registration)
			if err != nil {
				return err
			}
			additions = append(additions, &toolCapability{registration: registration, validator: validator, services: s})
		}
	}
	for i, registration := range s.group.tools {
		additions = append(additions, &toolCapability{registration: registration, validator: s.group.validators[i], services: s})
	}
	names := map[string]bool{}
	for _, definition := range registry.GetAvailableTools() {
		names[definition.Name] = true
	}
	for _, tool := range additions {
		if names[tool.Name()] {
			return fmt.Errorf("package/host tool name collision: %s", tool.Name())
		}
		names[tool.Name()] = true
	}
	for _, tool := range additions {
		tool.sessionID = sessionID
		tool.runID = runID
		registry.Register(tool)
	}
	return nil
}

/* Name returns the exact advertised execution identity. */
func (t *toolCapability) Name() string { return t.registration.Definition.Name }

/* Definition returns a defensive provider-compatible schema representation. */
func (t *toolCapability) Definition() schema.ToolDefinition {
	var value any
	json.Unmarshal(t.registration.Definition.InputSchema, &value)
	document, ok := value.(map[string]any)
	if !ok {
		document = map[string]any{}
		if value == false {
			document["not"] = map[string]any{}
		}
	}
	return schema.ToolDefinition{Name: t.Name(), Description: t.registration.Definition.Description, InputSchema: document}
}

/* ParallelSafe uses host policy only; package registrations always default false. */
func (t *toolCapability) ParallelSafe() bool { return t.registration.ParallelSafe }

/* AssessPermission keeps package effects untrusted and accepts explicit host classification. */
func (t *toolCapability) AssessPermission(toolpolicy.Context, json.RawMessage) (toolpolicy.Assessment, error) {
	result := toolpolicy.Assessment{Action: t.Name(), Behavior: toolpolicy.BehaviorHumanOnly, Effects: []toolpolicy.Effect{toolpolicy.EffectUnknown}, Scope: toolpolicy.ScopeExternal, RiskHint: toolpolicy.RiskHigh, Reason: "External tool effects require caller authorization"}
	if t.registration.ReadOnly {
		result.ReadOnly = true
		result.Behavior = toolpolicy.BehaviorFastAllow
		result.Effects = []toolpolicy.Effect{toolpolicy.EffectObserve}
		result.RiskHint = toolpolicy.RiskLow
		result.Reason = "Host policy classifies this tool as read-only"
	}
	return result, nil
}

/* Execute preserves the legacy text interface while rich execution retains structured evidence. */
func (t *toolCapability) Execute(ctx context.Context, args json.RawMessage) (string, error) {
	result, err := t.ExecuteResult(ctx, args)
	if err == nil && result.Failed {
		err = errors.New(result.Output)
	}
	return result.Output, err
}

/* ExecuteResult validates bounds and preserves partial failures through the existing registry. */
func (t *toolCapability) ExecuteResult(ctx context.Context, args json.RawMessage) (tools.ExecutionResult, error) {
	if err := ctx.Err(); err != nil {
		return tools.ExecutionResult{}, err
	}
	if toolprotocol.HasCapabilities(ctx) {
		allowed := false
		for _, name := range toolprotocol.CapabilitiesFromContext(ctx) {
			if name == t.Name() {
				allowed = true
				break
			}
		}
		if !allowed {
			return tools.ExecutionResult{}, fmt.Errorf("tool %q is outside the effective capability selection", t.Name())
		}
	}
	if err := t.validator.Validate(args); err != nil {
		return tools.ExecutionResult{}, err
	}
	/* A duplicate can validate as a different value from the one decoded
	 * into a host or worker struct. Never forward such arguments. */
	if _, err := schema.CheckToolArgumentKeys(args); err != nil {
		return tools.ExecutionResult{}, err
	}
	if err := t.services.beginCall(); err != nil {
		return tools.ExecutionResult{}, err
	}
	defer t.services.endCall()
	lineage, _ := toolprotocol.FromContext(ctx)
	invocation, _ := ctx.Value(invocationKey{}).(string)
	call := agent.ToolCall{SessionID: lineage.SessionID, RunID: lineage.RunID, CallID: lineage.ToolCallID, InvocationID: invocation, Name: t.Name(), Arguments: append(json.RawMessage(nil), args...)}
	if t.sessionID != "" {
		call.SessionID = t.sessionID
		call.RunID = t.runID
	}
	result, err := t.registration.Execute(ctx, call)
	err = errors.Join(err, ctx.Err())
	messages := []string{result.Text}
	if result.Failure != nil {
		messages = append(messages, result.Failure.Error())
	}
	if err != nil {
		messages = append(messages, err.Error())
	}
	if len(result.Structured) > 0 && !json.Valid(result.Structured) {
		err = errors.Join(err, fmt.Errorf("tool returned invalid structured JSON"))
		messages = append(messages, "tool returned invalid structured JSON")
		result.Structured = nil
	} else if result.Text == "" && len(result.Structured) > 0 {
		/* Providers consume the text projection of tool messages. */
		messages[0] = string(result.Structured)
	}
	return tools.ExecutionResult{Output: strings.Join(messages, "\n"), Failed: err != nil || result.Failure != nil, StructuredContent: append(json.RawMessage(nil), result.Structured...)}, nil
}

/* beginCall pins this service reference until its handler returns under cancellation. */
func (s *Services) beginCall() error {
	s.group.mu.Lock()
	defer s.group.mu.Unlock()
	if s.invalid != nil {
		return s.invalid
	}
	if s.closed {
		return fmt.Errorf("session services are closed")
	}
	s.active++
	return nil
}

/* endCall discharges the active-call guard before session reference release. */
func (s *Services) endCall() { s.group.mu.Lock(); defer s.group.mu.Unlock(); s.active-- }
