package agenthost

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/Zts0hg/vulpine/agent"
	vulpineruntime "github.com/Zts0hg/vulpine/internal/runtime"
	"github.com/Zts0hg/vulpine/internal/session"
)

/* host owns public session admissions and startup package resources. */
type host struct {
	composition     *composition
	mu              sync.Mutex
	closeMu         sync.Mutex
	closing, closed bool
	creating        int
	sessions        map[string]*embeddedSession
}

/* newHost constructs the private implementation of the public host contract. */
func newHost(ctx context.Context, config agent.Config) (*host, error) {
	c, err := newComposition(ctx, config)
	if err != nil {
		return nil, publicFailure(err, agent.CodeInvalidConfiguration, "construct", "", "")
	}
	return &host{composition: c, sessions: make(map[string]*embeddedSession)}, nil
}

/* CreateSession validates owned defaults and creates an explicit reusable core session. */
func (h *host) CreateSession(ctx context.Context, options agent.SessionOptions) (agent.Session, error) {
	return h.open(ctx, "", options)
}

/* OpenSession resumes only the requested durable identity in this host's fixed workspace. */
func (h *host) OpenSession(ctx context.Context, id string, options agent.SessionOptions) (agent.Session, error) {
	if id == "" {
		return nil, publicFailure(errors.New("session identity is required"), agent.CodeInvalidArguments, "open", "", "")
	}
	return h.open(ctx, id, options)
}

/* open reserves construction without holding a host lock across external-service startup. */
func (h *host) open(ctx context.Context, id string, options agent.SessionOptions) (agent.Session, error) {
	h.mu.Lock()
	if h.closing {
		h.mu.Unlock()
		return nil, publicFailure(errors.New("host is closed to new sessions"), agent.CodeSessionClosed, "open", id, "")
	}
	h.creating++
	h.mu.Unlock()
	defaults := cloneOptions(options.Defaults)
	_, _, err := h.composition.resolveOptions(defaults)
	var core *vulpineruntime.AgentSession
	if err == nil {
		if id == "" {
			core, err = h.composition.harness.CreateSession(ctx, vulpineruntime.Embedded, vulpineruntime.SessionOptions{WorkDir: h.composition.config.WorkDir})
		} else {
			core, err = h.composition.harness.OpenSession(ctx, vulpineruntime.Embedded, session.ID(id))
		}
	}
	h.mu.Lock()
	h.creating--
	if err != nil {
		h.mu.Unlock()
		return nil, publicFailure(err, agent.CodeInvalidConfiguration, "open", id, "")
	}
	s := &embeddedSession{host: h, core: core, defaults: defaults}
	h.sessions[string(core.Snapshot().ID)] = s
	closing := h.closing
	h.mu.Unlock()
	if closing {
		closeErr := s.Close(ctx)
		return nil, errors.Join(publicFailure(errors.New("host closed during session creation"), agent.CodeSessionClosed, "open", string(core.Snapshot().ID), ""), closeErr)
	}
	return s, nil
}

/* Catalog returns the loader's owned metadata copy without exposing process handles. */
func (h *host) Catalog() agent.Catalog { return h.composition.packages.Catalog() }

/* Close stops admission and closes sessions before releasing shared workers and leases. */
func (h *host) Close(ctx context.Context) error {
	h.mu.Lock()
	h.closing = true
	sessions := make([]*embeddedSession, 0, len(h.sessions))
	for _, s := range h.sessions {
		sessions = append(sessions, s)
	}
	creating, closed := h.creating, h.closed
	h.mu.Unlock()
	if closed {
		return nil
	}
	for _, s := range sessions {
		s.Cancel()
	}
	if !h.closeMu.TryLock() {
		return busyFailure("host cleanup is already in progress", "close", "")
	}
	defer h.closeMu.Unlock()
	var failures []error
	for _, s := range sessions {
		if err := s.Close(ctx); err != nil {
			failures = append(failures, err)
		}
	}
	if creating != 0 {
		failures = append(failures, busyFailure("host session construction is still active", "close", ""))
	}
	if len(failures) != 0 {
		return errors.Join(failures...)
	}
	terminal, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	if err := h.composition.close(terminal); err != nil {
		return publicFailure(err, agent.CodeExecutionFailed, "close", "", "")
	}
	h.mu.Lock()
	h.closed = true
	h.mu.Unlock()
	return nil
}
