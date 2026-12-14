package packageconfig

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/Zts0hg/foxharness/agent"
)

/* Stores binds user/project directory authorities. Close follows all operations. */
type Stores struct {
	user, project *os.Root
	projectPath   string
	sameBase      bool
}

/* Transaction is valid only inside Update; it borrows the locked scope root. */
type Transaction struct {
	ctx      context.Context
	root     *os.Root
	document recordDocument
	receipts *projectReceipts
	pending  map[string]Record
	dirty    bool
}

/* OpenStores opens existing scope bases without creating installation metadata. */
func OpenStores(userHome, projectRoot string) (*Stores, error) {
	if userHome == "" || projectRoot == "" {
		return nil, fmt.Errorf("user home and project root are required")
	}
	home, err := filepath.Abs(userHome)
	if err != nil {
		return nil, err
	}
	project, err := filepath.Abs(projectRoot)
	if err != nil {
		return nil, err
	}
	project, err = filepath.EvalSymlinks(project)
	if err != nil {
		return nil, err
	}
	u, err := os.OpenRoot(home)
	if err != nil {
		return nil, err
	}
	p, err := os.OpenRoot(project)
	if err != nil {
		u.Close()
		return nil, err
	}
	homeInfo, homeErr := u.Stat(".")
	projectInfo, projectErr := p.Stat(".")
	if err := errors.Join(homeErr, projectErr); err != nil {
		return nil, errors.Join(err, u.Close(), p.Close())
	}
	return &Stores{user: u, project: p, projectPath: project, sameBase: os.SameFile(homeInfo, projectInfo)}, nil
}

/* Close releases base handles; snapshots own their independent leases/roots. */
func (s *Stores) Close() error { return errors.Join(s.user.Close(), s.project.Close()) }

/*
openScope keeps project records, locks and generations separate when the
project root is also home. The normal home store always retains user scope.
*/
func (s *Stores) openScope(scope agent.Scope, create bool) (*os.Root, error) {
	switch scope {
	case agent.ScopeUser:
		return openDirectory(s.user, ".foxharness", create)
	case agent.ScopeProject:
		root, err := openDirectory(s.project, ".foxharness", create)
		if err != nil || !s.sameBase {
			return root, err
		}
		defer root.Close()
		return openDirectory(root, "project-packages", create)
	default:
		return nil, fmt.Errorf("explicit project or user scope is required")
	}
}

/*
PeerStorageIdentity identifies the other scope's existing storage without
creating it. A project stage can be nested inside the user's storage, which
also holds installation receipts outside the stage's own scope.
*/
func (s *Stores) PeerStorageIdentity(scope agent.Scope) (os.FileInfo, error) {
	var peer agent.Scope
	switch scope {
	case agent.ScopeProject:
		peer = agent.ScopeUser
	case agent.ScopeUser:
		peer = agent.ScopeProject
	default:
		return nil, fmt.Errorf("explicit project or user scope is required")
	}
	root, err := s.openScope(peer, false)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer root.Close()
	return root.Stat(".")
}

/* Update serializes one focused mutation and reports the rename commit point. */
func (s *Stores) Update(ctx context.Context, scope agent.Scope, change func(*Transaction) error) (committed bool, result error) {
	return s.UpdateWithSelections(ctx, scope, nil, change)
}

/*
UpdateWithSelections runs prepare against effective registrations before changing
one scope. The selections are borrowed only during prepare. Both scopes remain
locked in startup order through commit, including the user lock for a project's
first installation when neither scope has a record yet.
*/
func (s *Stores) UpdateWithSelections(ctx context.Context, scope agent.Scope, prepare func([]Selection) error, change func(*Transaction) error) (committed bool, result error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}
	if scope != agent.ScopeUser && scope != agent.ScopeProject {
		return false, fmt.Errorf("explicit project or user scope is required")
	}
	views := make(map[agent.Scope]*lockedScope)
	for _, current := range []agent.Scope{agent.ScopeUser, agent.ScopeProject} {
		if current != scope && prepare == nil {
			continue
		}
		view, err := s.lockScope(ctx, current, current == scope || current == agent.ScopeUser, current != scope)
		if err != nil {
			return false, err
		}
		if view != nil {
			defer func() { result = errors.Join(result, view.close()) }()
			views[current] = view
		}
	}
	if prepare != nil {
		snapshot, err := s.selections(ctx, views, false, false)
		if err == nil {
			err = prepare(snapshot.Selections)
		}
		if err := errors.Join(err, snapshot.Close()); err != nil {
			return false, err
		}
	}
	if err := ctx.Err(); err != nil {
		return false, err
	}
	target := views[scope]
	tx := &Transaction{ctx: ctx, root: target.root, document: target.document, receipts: s.receipts(scope)}
	if change == nil {
		return false, fmt.Errorf("mutation callback is required")
	}
	if err := change(tx); err != nil {
		return false, err
	}
	if err := ctx.Err(); err != nil {
		return false, err
	}
	for _, view := range views {
		if view.lock == nil {
			if _, err := view.root.Lstat("packages.lock"); !errors.Is(err, os.ErrNotExist) {
				return false, fmt.Errorf("project package lock changed during selection")
			}
		} else if err := verifyStoreFile(view.root, "packages.lock", view.lock); err != nil {
			return false, err
		}
	}
	if !tx.dirty {
		return false, nil
	}
	return tx.commit()
}

/* Record returns the selected identity without masking malformed metadata. */
func (t *Transaction) Record(name string) (Record, bool, error) {
	raw, ok := t.document.packages[name]
	if !ok {
		return Record{}, false, nil
	}
	record, err := decodeRecord(name, raw)
	if err == nil {
		if _, pending := t.pending[name]; !pending {
			err = t.receipts.verify(record)
		}
	}
	return record, true, err
}

/* Select replaces only known fields of one record after structural validation. */
func (t *Transaction) Select(record Record) error {
	if err := record.Validate(); err != nil {
		return err
	}
	raw, err := mergeRecord(t.document.packages[record.Name], record)
	if err != nil {
		return err
	}
	t.document.packages[record.Name] = raw
	if t.receipts != nil {
		if t.pending == nil {
			t.pending = make(map[string]Record)
		}
		t.pending[record.Name] = record
	}
	t.dirty = true
	return nil
}

/* Remove deletes only a scope's selection, never its original source. */
func (t *Transaction) Remove(name string) error {
	if _, ok := t.document.packages[name]; !ok {
		return fmt.Errorf("package %q is not selected in this scope", name)
	}
	delete(t.document.packages, name)
	delete(t.pending, name)
	t.dirty = true
	return nil
}

/* acquireStoreLock keeps a stable OS lock file; lock files are never unlinked. */
func acquireStoreLock(ctx context.Context, root *os.Root, name string, shared, wait bool) (*os.File, bool, error) {
	return openStoreLock(ctx, root, name, shared, wait, os.O_CREATE|os.O_RDWR)
}

/* openStoreLock permits read-only shared locking of an existing peer store. */
func openStoreLock(ctx context.Context, root *os.Root, name string, shared, wait bool, flags int) (*os.File, bool, error) {
	if err := ctx.Err(); err != nil {
		return nil, false, err
	}
	f, err := openStoreFile(root, name, flags)
	if err != nil {
		return nil, false, err
	}
	for {
		ok, err := tryFileLock(f, shared)
		if err != nil {
			f.Close()
			return nil, false, err
		}
		if ok {
			if err := errors.Join(ctx.Err(), verifyStoreFile(root, name, f)); err != nil {
				f.Close()
				return nil, false, err
			}
			return f, false, nil
		}
		if !wait {
			f.Close()
			return nil, true, nil
		}
		timer := time.NewTimer(10 * time.Millisecond)
		select {
		case <-ctx.Done():
			timer.Stop()
			f.Close()
			return nil, false, ctx.Err()
		case <-timer.C:
		}
	}
}

/* generationLease locks metadata outside immutable content under scope lock. */
func generationLease(ctx context.Context, root *os.Root, name, digest string, shared, wait bool) (*os.File, bool, error) {
	if err := validateName(name, 24); err != nil {
		return nil, false, err
	}
	if !generationPattern.MatchString(digest) {
		return nil, false, fmt.Errorf("invalid generation digest")
	}
	leases, err := openDirectory(root, "package-leases", true)
	if err != nil {
		return nil, false, err
	}
	defer leases.Close()
	owner, err := openDirectory(leases, name, true)
	if err != nil {
		return nil, false, err
	}
	defer owner.Close()
	return acquireStoreLock(ctx, owner, digest+".lock", shared, wait)
}

/* openGeneration opens only the validated immutable path beneath managed cache. */
func openGeneration(root *os.Root, name, digest string) (*os.Root, error) {
	cache, err := openDirectory(root, "package-cache", false)
	if err != nil {
		return nil, err
	}
	defer cache.Close()
	owner, err := openDirectory(cache, name, false)
	if err != nil {
		return nil, err
	}
	defer owner.Close()
	return openDirectory(owner, digest, false)
}

/*
RemoveGeneration removes unselected, unleased owned content under scope lock.

Call it in a separate Update after selection commit; pending edits cannot justify
deleting a generation still selected by the persisted document.
*/
func (t *Transaction) RemoveGeneration(name, digest string) (busy bool, result error) {
	if err := t.ctx.Err(); err != nil {
		return false, err
	}
	if t.dirty {
		return false, fmt.Errorf("generation cleanup requires a separate committed selection transaction")
	}
	if err := validateName(name, 24); err != nil {
		return false, err
	}
	if !generationPattern.MatchString(digest) {
		return false, fmt.Errorf("invalid generation digest")
	}
	for key, raw := range t.document.packages {
		record, err := decodeRecord(key, raw)
		if err != nil {
			return false, fmt.Errorf("cleanup cannot establish selection ownership: %w", err)
		}
		if record.Name == name && record.Generation == digest {
			return false, fmt.Errorf("generation is still selected")
		}
	}
	if t.receipts != nil {
		dir, markers, err := t.receipts.generationMarkers(name, digest)
		if err != nil || dir == nil {
			return false, err
		}
		defer func() {
			if !busy && result == nil {
				for _, marker := range markers {
					result = errors.Join(result, dir.Remove(marker))
				}
			}
			result = errors.Join(result, dir.Close())
		}()
	}
	lock, busy, err := generationLease(t.ctx, t.root, name, digest, false, false)
	if err != nil || busy {
		return busy, err
	}
	defer lock.Close()
	cache, err := openDirectory(t.root, "package-cache", false)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	defer cache.Close()
	owner, err := openDirectory(cache, name, false)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	defer owner.Close()
	content, err := openDirectory(owner, digest, false)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if err := content.Close(); err != nil {
		return false, err
	}
	if err := t.ctx.Err(); err != nil {
		return false, err
	}
	return false, owner.RemoveAll(digest)
}

/* jsonEncode serializes metadata deterministically without indentation changes. */
func jsonEncode(value any) (json.RawMessage, error) { return json.Marshal(value) }
