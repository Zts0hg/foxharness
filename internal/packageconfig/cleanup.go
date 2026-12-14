package packageconfig

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/Zts0hg/foxharness/agent"
)

/* CleanupUnused retries interrupted cleanup of managed generations in both scopes without creating absent stores. */
func (s *Stores) CleanupUnused(ctx context.Context) error {
	for _, scope := range []agent.Scope{agent.ScopeUser, agent.ScopeProject} {
		if err := s.cleanupScope(ctx, scope); err != nil {
			return fmt.Errorf("%s managed generation cleanup: %w", scope, err)
		}
	}
	return nil
}

/* cleanupScope isolates maintenance so a broken store cannot prevent independent host startup. */
func (s *Stores) cleanupScope(ctx context.Context, scope agent.Scope) error {
	root, err := s.openScope(scope, false)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if _, err := root.Lstat("package-cache"); errors.Is(err, os.ErrNotExist) {
		return root.Close()
	} else if err != nil {
		return errors.Join(err, root.Close())
	}
	err = withCleanupTransaction(ctx, root, s.receipts(scope), func(tx *Transaction) error { return tx.cleanupUnused() })
	return errors.Join(err, root.Close())
}

/* withCleanupTransaction rereads persisted selection under its scope lock before deletion. */
func withCleanupTransaction(ctx context.Context, root *os.Root, receipts *projectReceipts, cleanup func(*Transaction) error) (result error) {
	lock, _, err := acquireStoreLock(ctx, root, "packages.lock", false, true)
	if err != nil {
		return err
	}
	defer func() { result = errors.Join(result, lock.Close()) }()
	doc, err := readRecords(root)
	if err != nil {
		return err
	}
	return cleanup(&Transaction{ctx: ctx, root: root, document: doc, receipts: receipts})
}

/* cleanupSelections conservatively retains all content when a malformed record prevents proving ownership. */
func (t *Transaction) cleanupSelections() (map[string]string, bool) {
	selected := make(map[string]string, len(t.document.packages))
	for name := range t.document.packages {
		record, _, err := t.Record(name)
		if err != nil {
			return nil, false
		}
		selected[record.Name] = record.Generation
	}
	return selected, true
}

/* directoryEntries reads only the already opened directory authority. */
func directoryEntries(root *os.Root) ([]os.DirEntry, error) {
	f, err := root.Open(".")
	if err != nil {
		return nil, err
	}
	entries, err := f.ReadDir(-1)
	return entries, errors.Join(err, f.Close())
}

/* cleanupUnused treats unselected managed directories as durable cleanup work and retains every active lease. */
func (t *Transaction) cleanupUnused() error {
	selected, known := t.cleanupSelections()
	if !known {
		return nil
	}
	cache, err := openDirectory(t.root, "package-cache", false)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer cache.Close()
	owners, err := directoryEntries(cache)
	if err != nil {
		return err
	}
	for _, owner := range owners {
		if !owner.IsDir() || validateName(owner.Name(), 24) != nil {
			continue
		}
		directory, err := openDirectory(cache, owner.Name(), false)
		if err != nil {
			return err
		}
		generations, readErr := directoryEntries(directory)
		if err := errors.Join(readErr, directory.Close()); err != nil {
			return err
		}
		for _, generation := range generations {
			if !generation.IsDir() || !generationPattern.MatchString(generation.Name()) || selected[owner.Name()] == generation.Name() {
				continue
			}
			if _, err := t.RemoveGeneration(owner.Name(), generation.Name()); err != nil {
				return err
			}
		}
	}
	return t.ctx.Err()
}

/* cleanupReleased retries this generation after release using an independent, bounded cleanup lifetime. */
func cleanupReleased(root *os.Root, record Record, receipts *projectReceipts) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return withCleanupTransaction(ctx, root, receipts, func(tx *Transaction) error {
		selected, known := tx.cleanupSelections()
		if !known || selected[record.Name] == record.Generation {
			return nil
		}
		_, err := tx.RemoveGeneration(record.Name, record.Generation)
		return err
	})
}
