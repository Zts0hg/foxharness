package packageloader

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"

	"github.com/Zts0hg/vulpine/agent"
	"github.com/Zts0hg/vulpine/internal/packageconfig"
	vulpineruntime "github.com/Zts0hg/vulpine/internal/runtime"
)

/* Services combines borrowed package capabilities with session-owned MCP services. */
type Services struct {
	group    *serviceGroup
	mcp      vulpineruntime.SessionServices
	borrowed bool
	closed   bool
	invalid  error
	active   int
}

/* serviceGroup coordinates child references without transferring parent ownership. */
type serviceGroup struct {
	mu         sync.Mutex
	owner      *Owner
	mcp        vulpineruntime.SessionServices
	tools      []agent.ToolRegistration
	borrowers  int
	validators []*packageconfig.CompiledSchema
}

/* NewServices acquires a host reference and retains the actual MCP owner handle. */
func (o *Owner) NewServices(mcp vulpineruntime.SessionServices, registrations []agent.ToolRegistration) (*Services, error) {
	if mcp != nil {
		if _, ok := mcp.(interface {
			Borrow() vulpineruntime.SessionServices
		}); !ok {
			return nil, fmt.Errorf("MCP services do not support borrowing")
		}
	}
	tools := make([]agent.ToolRegistration, len(registrations))
	validators := make([]*packageconfig.CompiledSchema, len(registrations))
	names := map[string]bool{}
	if mcp != nil {
		for _, capability := range mcp.Capabilities() {
			names[capability.Name] = true
		}
	}
	for _, tool := range o.Catalog().Tools {
		names[tool.Name] = true
	}
	for i, registration := range registrations {
		if names[registration.Definition.Name] {
			return nil, fmt.Errorf("host tool %q conflicts with an external capability", registration.Definition.Name)
		}
		names[registration.Definition.Name] = true
		var err error
		validators[i], err = compileTool(registration)
		if err != nil {
			return nil, err
		}
		tools[i] = registration
		tools[i].Definition.InputSchema = append(json.RawMessage(nil), registration.Definition.InputSchema...)
	}
	if err := o.retain(); err != nil {
		return nil, err
	}
	group := &serviceGroup{owner: o, mcp: mcp, tools: tools, validators: validators}
	return &Services{group: group, mcp: mcp}, nil
}

/* retain prevents host cleanup while a session or child owns capabilities. */
func (o *Owner) retain() error {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.closing {
		return fmt.Errorf("package host is closed")
	}
	o.references++
	return nil
}

/* release discharges exactly one session capability reference. */
func (o *Owner) release() { o.mu.Lock(); defer o.mu.Unlock(); o.references-- }

/* Capabilities returns the combined current MCP and fixed package/host selection. */
func (s *Services) Capabilities() []vulpineruntime.ExternalCapability {
	s.group.mu.Lock()
	defer s.group.mu.Unlock()
	if s.closed || s.invalid != nil {
		return nil
	}
	var result []vulpineruntime.ExternalCapability
	if s.mcp != nil {
		result = append(result, s.mcp.Capabilities()...)
	}
	for _, tool := range s.group.owner.Catalog().Tools {
		result = append(result, vulpineruntime.ExternalCapability{Name: tool.Name})
	}
	for _, tool := range s.group.tools {
		result = append(result, vulpineruntime.ExternalCapability{Name: tool.Definition.Name, ReadOnly: tool.ReadOnly})
	}
	return result
}

/* Borrow acquires child references and a real MCP borrowed handle. */
func (s *Services) Borrow() vulpineruntime.SessionServices {
	s.group.mu.Lock()
	defer s.group.mu.Unlock()
	child := &Services{group: s.group, borrowed: true}
	if s.closed || s.invalid != nil {
		child.invalid = fmt.Errorf("cannot borrow closed services")
		return child
	}
	if err := s.group.owner.retain(); err != nil {
		child.invalid = err
		return child
	}
	if s.group.mcp != nil {
		child.mcp = s.group.mcp.(interface {
			Borrow() vulpineruntime.SessionServices
		}).Borrow()
	}
	s.group.borrowers++
	return child
}

/* MCPServices exposes only the retained handle required by the mounting adapter. */
func (s *Services) MCPServices() (vulpineruntime.SessionServices, error) {
	s.group.mu.Lock()
	defer s.group.mu.Unlock()
	if s.invalid != nil {
		return nil, s.invalid
	}
	if s.closed {
		return nil, fmt.Errorf("session services are closed")
	}
	return s.mcp, nil
}

/* Reconnect grants only a live parent with no active children MCP reconnect authority. */
func (s *Services) Reconnect(ctx context.Context, name string) error {
	s.group.mu.Lock()
	defer s.group.mu.Unlock()
	if s.invalid != nil {
		return s.invalid
	}
	if s.closed || s.borrowed {
		return fmt.Errorf("closed or borrowed services cannot reconnect")
	}
	if s.group.borrowers != 0 {
		return fmt.Errorf("cannot reconnect while child services are active")
	}
	if s.mcp == nil {
		return fmt.Errorf("session has no MCP services")
	}
	return s.mcp.Reconnect(ctx, name)
}

/*
	Close releases this reference after active calls and children finish. MCP

shutdown is terminal even when it reports a cleanup error; that error must not
retain the independent package reference beyond the session's one close.
*/
func (s *Services) Close(ctx context.Context) error {
	s.group.mu.Lock()
	defer s.group.mu.Unlock()
	if s.closed {
		return nil
	}
	if s.invalid != nil {
		s.closed = true
		return nil
	}
	if s.active != 0 {
		return fmt.Errorf("tool calls are still active")
	}
	if !s.borrowed && s.group.borrowers != 0 {
		return fmt.Errorf("child services are still active")
	}
	var closeErr error
	if s.mcp != nil {
		closeErr = s.mcp.Close(ctx)
	}
	s.closed = true
	if s.borrowed {
		s.group.borrowers--
	}
	s.group.owner.release()
	return closeErr
}
