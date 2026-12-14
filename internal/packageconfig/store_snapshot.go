package packageconfig

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sort"
	"sync"

	"github.com/Zts0hg/foxharness/agent"
)

/*
Selection owns one effective record and its opened generation lease.

Err attributes an invalid selected record without substituting another scope.
*/
type Selection struct {
	/* Record identifies the selected managed content. */
	Record Record
	/* Scope identifies the overriding availability scope. */
	Scope agent.Scope
	/* Shadowed identifies a user record superseded by a project selection in management views. */
	Shadowed bool
	/* Root is the leased generation authority, or nil when unavailable. */
	Root *os.Root
	/* Err attributes invalid metadata or unavailable content to this selection. */
	Err         error
	lease       *os.File
	cleanupRoot *os.Root
	receipts    *projectReceipts
}

/* Snapshot keeps selected generations alive independently of later management. */
type Snapshot struct {
	/* Selections contains effective packages in name order, including failures. */
	Selections []Selection
	/* StoreErrors reports scope failures separately from individual package selections at startup. */
	StoreErrors map[agent.Scope]error
	mu          sync.Mutex
	closeOnce   sync.Once
	closeErr    error
}

/* Close releases content handles and their process-released leases exactly once. */
func (s *Snapshot) Close() error {
	if s == nil {
		return nil
	}
	s.closeOnce.Do(func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		for i := range s.Selections {
			s.closeErr = errors.Join(s.closeErr, closeSelection(&s.Selections[i]))
		}
	})
	return s.closeErr
}

/* Release closes one rejected selection while retaining other generation leases. */
func (s *Snapshot) Release(name string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.Selections {
		if s.Selections[i].Record.Name == name {
			return closeSelection(&s.Selections[i])
		}
	}
	return fmt.Errorf("selection %q is absent", name)
}

/* closeSelection releases one owned handle/lease pair and clears its ownership. */
func closeSelection(item *Selection) error {
	var err error
	if item.Root != nil {
		err = item.Root.Close()
		item.Root = nil
	}
	if item.lease != nil {
		err = errors.Join(err, item.lease.Close())
		item.lease = nil
	}
	if item.cleanupRoot != nil {
		err = errors.Join(err, cleanupReleased(item.cleanupRoot, item.Record, item.receipts), item.cleanupRoot.Close())
		item.cleanupRoot = nil
	}
	if item.receipts != nil {
		err = errors.Join(err, item.receipts.home.Close())
		item.receipts = nil
	}
	return err
}

/* lockedScope retains a scope's selection lock until its active generations have leases. */
type lockedScope struct {
	root     *os.Root
	lock     *os.File
	document recordDocument
}

/* close releases the selection lock before dropping the directory authority. */
func (v *lockedScope) close() error {
	if v.lock == nil {
		return v.root.Close()
	}
	return errors.Join(v.lock.Close(), v.root.Close())
}

/* lockScope opens the target or a peer used to determine effective registrations. */
func (s *Stores) lockScope(ctx context.Context, scope agent.Scope, create, shared bool) (*lockedScope, error) {
	root, err := s.openScope(scope, create)
	if !create && errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if !create {
		if _, err := root.Lstat("packages.json"); errors.Is(err, os.ErrNotExist) {
			return nil, root.Close()
		} else if err != nil {
			return nil, errors.Join(err, root.Close())
		}
	}
	view := &lockedScope{root: root}
	if !create && shared {
		/* A user installation must not create lock files in a shared checkout.
		If only packages.json was copied, verify the lock remains absent before commit. */
		view.lock, _, err = openStoreLock(ctx, root, "packages.lock", true, true, os.O_RDONLY)
		if errors.Is(err, os.ErrNotExist) {
			err = nil
		}
	} else {
		view.lock, _, err = acquireStoreLock(ctx, root, "packages.lock", shared, true)
	}
	if err != nil {
		return nil, errors.Join(err, root.Close())
	}
	view.document, err = readRecords(root)
	if err != nil {
		return nil, errors.Join(err, view.close())
	}
	return view, nil
}

/* SnapshotLeased reads effective records strictly, without fallback on malformed documents. */
func (s *Stores) SnapshotLeased(ctx context.Context) (*Snapshot, error) {
	return s.snapshotLeased(ctx, false, nil)
}

/* SnapshotAllLeased retains both scope records for management without changing startup precedence. */
func (s *Stores) SnapshotAllLeased(ctx context.Context) (*Snapshot, error) {
	return s.snapshotLeased(ctx, true, nil)
}

/* StartupSnapshot reports unusable stores and deferred cleanup separately from fatal cancellation. */
func (s *Stores) StartupSnapshot(ctx context.Context) (*Snapshot, error) {
	failures := make(map[agent.Scope]error)
	snapshot, err := s.snapshotLeased(ctx, false, failures)
	if err != nil {
		return nil, err
	}
	for _, scope := range []agent.Scope{agent.ScopeUser, agent.ScopeProject} {
		if failures[scope] != nil {
			continue
		}
		if err := s.cleanupScope(ctx, scope); err != nil {
			failures[scope] = fmt.Errorf("managed generation cleanup failed: %w", err)
		}
	}
	if err := ctx.Err(); err != nil {
		return nil, errors.Join(err, snapshot.Close())
	}
	snapshot.StoreErrors = failures
	return snapshot, nil
}

/* snapshotLeased reads both scopes under one ordered lock interval before acquiring generation leases. */
func (s *Stores) snapshotLeased(ctx context.Context, all bool, failures map[agent.Scope]error) (snapshot *Snapshot, result error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	var locks []*lockedScope
	defer func() {
		for i := len(locks) - 1; i >= 0; i-- {
			result = errors.Join(result, locks[i].close())
		}
		if result != nil && snapshot != nil {
			result = errors.Join(result, snapshot.Close())
			snapshot = nil
		}
	}()
	views := map[agent.Scope]*lockedScope{}
	for _, scope := range []agent.Scope{agent.ScopeUser, agent.ScopeProject} {
		held, err := s.lockScope(ctx, scope, false, false)
		if err != nil {
			if failures == nil || ctx.Err() != nil {
				return nil, fmt.Errorf("%s packages: %w", scope, err)
			}
			failures[scope] = fmt.Errorf("cannot read package selections: %w", err)
			if scope == agent.ScopeProject {
				/* The unreadable project may shadow any user record. */
				delete(views, agent.ScopeUser)
			}
			continue
		}
		if held != nil {
			locks = append(locks, held)
			views[scope] = held
		}
	}
	return s.selections(ctx, views, all, true)
}

/* selections opens effective generations. Only views outliving the scope locks need leases. */
func (s *Stores) selections(ctx context.Context, views map[agent.Scope]*lockedScope, all, lease bool) (*Snapshot, error) {
	selected := map[string]agent.Scope{}
	for _, scope := range []agent.Scope{agent.ScopeUser, agent.ScopeProject} {
		if view := views[scope]; view != nil {
			for name := range view.document.packages {
				selected[name] = scope
			}
		}
	}
	names := make([]string, 0, len(selected))
	for name := range selected {
		names = append(names, name)
	}
	sort.Strings(names)
	snapshot := &Snapshot{}
	for _, name := range names {
		if err := ctx.Err(); err != nil {
			return snapshot, err
		}
		for _, scope := range []agent.Scope{agent.ScopeUser, agent.ScopeProject} {
			if !all && scope != selected[name] {
				continue
			}
			view := views[scope]
			if view == nil {
				continue
			}
			raw, exists := view.document.packages[name]
			if !exists {
				continue
			}
			record, err := decodeRecord(name, raw)
			receipts := s.receipts(scope)
			if err == nil {
				err = receipts.verify(record)
			}
			item := Selection{Record: record, Scope: scope, Err: err, Shadowed: scope != selected[name]}
			if err == nil && !lease {
				item.Root, item.Err = openGeneration(view.root, name, record.Generation)
			} else if err == nil {
				item.lease, _, item.Err = generationLease(ctx, view.root, name, record.Generation, true, true)
				if item.Err == nil {
					item.Root, item.Err = openGeneration(view.root, name, record.Generation)
				}
				if item.Err == nil && receipts != nil {
					receipts.home, item.Err = OpenChildRoot(receipts.home, ".")
					if item.Err == nil {
						item.receipts = receipts
					}
				}
				if item.Err == nil {
					item.cleanupRoot, item.Err = OpenChildRoot(view.root, ".")
				}
				if item.Err != nil && item.lease != nil {
					item.Err = errors.Join(item.Err, item.lease.Close())
					item.lease = nil
				}
			}
			snapshot.Selections = append(snapshot.Selections, item)
		}
	}
	return snapshot, ctx.Err()
}
