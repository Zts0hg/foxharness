package packageconfig

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Zts0hg/foxharness/agent"
)

/* TestCancelledGenerationCleanupKeepsContent prevents new deletion after cancellation. */
func TestCancelledGenerationCleanupKeepsContent(t *testing.T) {
	stores, _, project := storeFixture(t)
	record := testRecord("1.0.0", "a")
	publishFixture(t, project, record)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	_, err := stores.Update(ctx, agent.ScopeProject, func(tx *Transaction) error {
		cancel()
		_, err := tx.RemoveGeneration(record.Name, record.Generation)
		return err
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("cleanup error=%v", err)
	}
	if _, err := os.Stat(filepath.Join(project, ".foxharness", "package-cache", record.Name, record.Generation)); err != nil {
		t.Fatalf("cancelled cleanup deleted content: %v", err)
	}
}

/* TestRecordCommitFailureBoundaries covers T009-S03/S05 actual commit ownership. */
func TestRecordCommitFailureBoundaries(t *testing.T) {
	for _, phase := range []string{"temporary_create", "rename", "post_commit_sync"} {
		t.Run(phase, func(t *testing.T) {
			stores, _, project := storeFixture(t)
			selectFixture(t, stores, agent.ScopeProject, testRecord("1.0.0", "a"))
			root, err := os.OpenRoot(filepath.Join(project, ".foxharness"))
			if err != nil {
				t.Fatal(err)
			}
			defer root.Close()
			before, err := root.ReadFile("packages.json")
			if err != nil {
				t.Fatal(err)
			}
			doc, err := readRecords(root)
			if err != nil {
				t.Fatal(err)
			}
			doc.packages["sample"], err = mergeRecord(doc.packages["sample"], testRecord("2.0.0", "b"))
			if err != nil {
				t.Fatal(err)
			}
			marker := errors.New("injected " + phase)
			ops := defaultRecordWriteOperations()
			switch phase {
			case "temporary_create":
				ops.create = func(*os.Root, string) (*os.File, error) { return nil, marker }
			case "rename":
				ops.rename = func(*os.Root, string, string) error { return marker }
			case "post_commit_sync":
				ops.sync = func(*os.Root) error { return marker }
			}
			committed, err := writeRecordsUsing(root, doc, ops)
			if !errors.Is(err, marker) || committed != (phase == "post_commit_sync") {
				t.Fatalf("commit=%v error=%v", committed, err)
			}
			after, err := root.ReadFile("packages.json")
			if err != nil {
				t.Fatal(err)
			}
			if phase != "post_commit_sync" && string(after) != string(before) {
				t.Fatal("precommit failure replaced authority")
			}
			if phase == "post_commit_sync" && string(after) == string(before) {
				t.Fatal("commit point was misreported")
			}
			entries, err := os.ReadDir(filepath.Join(project, ".foxharness"))
			if err != nil {
				t.Fatal(err)
			}
			for _, entry := range entries {
				if filepath.Ext(entry.Name()) == ".tmp" {
					t.Fatalf("owned temp leaked: %s", entry.Name())
				}
			}
		})
	}
}

/* TestStoreLockWaitCancellation serializes mutation without stale lock recovery. */
func TestStoreLockWaitCancellation(t *testing.T) {
	stores, _, project := storeFixture(t)
	selectFixture(t, stores, agent.ScopeProject, testRecord("1.0.0", "a"))
	root, err := os.OpenRoot(filepath.Join(project, ".foxharness"))
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	lock, _, err := acquireStoreLock(context.Background(), root, "packages.lock", false, true)
	if err != nil {
		t.Fatal(err)
	}
	defer lock.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	committed, err := stores.Update(ctx, agent.ScopeProject, func(*Transaction) error { t.Error("entered locked mutation"); return nil })
	if committed || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("locked update=%v/%v", committed, err)
	}
	if _, err := root.Stat("packages.lock"); err != nil {
		t.Fatal("contender removed shared lock identity", err)
	}
	if err := lock.Close(); err != nil {
		t.Fatal(err)
	}
	selectFixture(t, stores, agent.ScopeProject, testRecord("2.0.0", "b"))
}

/* TestConcurrentStoreMutationsPreserveRecords tests separate handle owners. */
func TestConcurrentStoreMutationsPreserveRecords(t *testing.T) {
	stores, home, project := storeFixture(t)
	other, err := OpenStores(home, project)
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	start := make(chan struct{})
	results := make(chan error, 2)
	for index, owner := range []*Stores{stores, other} {
		go func(index int, owner *Stores) {
			<-start
			record := testRecord("1.0.0", "a")
			record.Name = []string{"first", "second"}[index]
			_, err := owner.Update(context.Background(), agent.ScopeProject, func(tx *Transaction) error { return tx.Select(record) })
			results <- err
		}(index, owner)
	}
	close(start)
	for range 2 {
		if err := <-results; err != nil {
			t.Error(err)
		}
	}
	if t.Failed() {
		return
	}
	_, err = stores.Update(context.Background(), agent.ScopeProject, func(tx *Transaction) error {
		for _, name := range []string{"first", "second"} {
			if _, ok, err := tx.Record(name); err != nil || !ok {
				t.Errorf("lost concurrent selection %s/%v", name, err)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

/* TestConcurrentFirstLockCreation isolates shared-file creation from mutation. */
func TestConcurrentFirstLockCreation(t *testing.T) {
	dir := t.TempDir()
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	for index := 0; index < 100; index++ {
		name := fmt.Sprintf("lock-%d", index)
		start := make(chan struct{})
		results := make(chan error, 2)
		for range 2 {
			go func() {
				<-start
				file, err := openStoreFile(root, name, os.O_CREATE|os.O_RDWR)
				if err == nil {
					err = file.Close()
				}
				results <- err
			}()
		}
		close(start)
		for range 2 {
			if err := <-results; err != nil {
				t.Errorf("shared first open %s: %v", name, err)
			}
		}
	}
}

/* TestSnapshotCancellationReleasesScopeLocks distinguishes cancellation from rejection. */
func TestSnapshotCancellationReleasesScopeLocks(t *testing.T) {
	stores, _, project := storeFixture(t)
	record := testRecord("1.0.0", "a")
	publishFixture(t, project, record)
	selectFixture(t, stores, agent.ScopeProject, record)
	root, err := os.OpenRoot(filepath.Join(project, ".foxharness"))
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	lock, _, err := generationLease(context.Background(), root, record.Name, record.Generation, false, true)
	if err != nil {
		t.Fatal(err)
	}
	defer lock.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	snapshot, err := stores.SnapshotLeased(ctx)
	if snapshot != nil {
		snapshot.Close()
	}
	if !errors.Is(err, context.DeadlineExceeded) || snapshot != nil {
		t.Fatalf("cancelled snapshot=%+v/%v", snapshot, err)
	}
	selectFixture(t, stores, agent.ScopeProject, testRecord("2.0.0", "b"))
}

/* TestStoreOpenedObjectReplacement rejects a different path after an open. */
func TestStoreOpenedObjectReplacement(t *testing.T) {
	root, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	f, err := openStoreFile(root, "authority", os.O_CREATE|os.O_EXCL|os.O_RDWR)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := root.Rename("authority", "original"); err != nil {
		t.Fatal(err)
	}
	replacement, err := openStoreFile(root, "authority", os.O_CREATE|os.O_EXCL|os.O_RDWR)
	if err != nil {
		t.Fatal(err)
	}
	replacement.Close()
	if err := verifyStoreFile(root, "authority", f); err == nil {
		t.Fatal("replaced authority passed opened-object validation")
	}
}
