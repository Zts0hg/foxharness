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
}

/* Snapshot keeps selected generations alive independently of later management. */
type Snapshot struct {
	/* Selections contains effective packages in name order, including failures. */
	Selections []Selection
	mu         sync.Mutex
	closeOnce  sync.Once
	closeErr   error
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
		err = errors.Join(err, cleanupReleased(item.cleanupRoot, item.Record), item.cleanupRoot.Close())
		item.cleanupRoot = nil
	}
	return err
}

/* lockedScope retains one physical configuration lock with semantic scope views. */
type lockedScope struct {
	root     *os.Root
	lock     *os.File
	info     os.FileInfo
	document recordDocument
}

/*
SnapshotLeased locks user then project and acquires leases before unlocking.

Absent scopes require no write. The same physical scope is locked once even if
both availability names point to it. Malformed documents return no fallback.
*/
func (s *Stores) SnapshotLeased(ctx context.Context) (*Snapshot, error) {
	return s.snapshotLeased(ctx, false)
}

/* SnapshotAllLeased retains both scope records for management without changing startup precedence. */
func (s *Stores) SnapshotAllLeased(ctx context.Context) (*Snapshot, error) {
	return s.snapshotLeased(ctx, true)
}

/* snapshotLeased reads both scopes under one ordered lock interval before acquiring generation leases. */
func (s *Stores) snapshotLeased(ctx context.Context, all bool) (snapshot *Snapshot, result error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	var locks []*lockedScope
	defer func() {
		for i := len(locks) - 1; i >= 0; i-- {
			result = errors.Join(result, locks[i].lock.Close(), locks[i].root.Close())
		}
		if result != nil && snapshot != nil {
			result = errors.Join(result, snapshot.Close())
			snapshot = nil
		}
	}()
	views := map[agent.Scope]*lockedScope{}
	for _, scope := range []agent.Scope{agent.ScopeUser, agent.ScopeProject} {
		base, _ := s.scope(scope)
		root, err := openDirectory(base, ".foxharness", false)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("%s packages: %w", scope, err)
		}
		if _, err := root.Lstat("packages.json"); errors.Is(err, os.ErrNotExist) {
			root.Close()
			continue
		} else if err != nil {
			root.Close()
			return nil, err
		}
		info, err := root.Stat(".")
		if err != nil {
			root.Close()
			return nil, err
		}
		var existing *lockedScope
		for _, held := range locks {
			if os.SameFile(info, held.info) {
				existing = held
				break
			}
		}
		if existing != nil {
			root.Close()
			views[scope] = existing
			continue
		}
		lock, _, err := acquireStoreLock(ctx, root, "packages.lock", false, true)
		if err != nil {
			root.Close()
			return nil, err
		}
		held := &lockedScope{root: root, lock: lock, info: info}
		locks = append(locks, held)
		held.document, err = readRecords(root)
		if err != nil {
			return nil, fmt.Errorf("%s packages: %w", scope, err)
		}
		views[scope] = held
	}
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
	snapshot = &Snapshot{}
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
			item := Selection{Record: record, Scope: scope, Err: err, Shadowed: scope != selected[name]}
			if err == nil {
				item.lease, _, item.Err = generationLease(ctx, view.root, name, record.Generation, true, true)
				if item.Err == nil {
					item.Root, item.Err = openGeneration(view.root, name, record.Generation)
				}
				if item.Err == nil {
					item.cleanupRoot, item.Err = view.root.OpenRoot(".")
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
