package packageconfig

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/Zts0hg/foxharness/agent"
)

/* TestStagingPublicationIsSeparateFromSelection covers owned rename and cleanup. */
func TestStagingPublicationIsSeparateFromSelection(t *testing.T) {
	stores, _, project := storeFixture(t)
	record := testRecord("1.0.0", "a")
	committed, err := stores.Update(context.Background(), agent.ScopeProject, func(tx *Transaction) error {
		stage, err := tx.NewStage()
		if err != nil {
			return err
		}
		defer stage.Close()
		if err := stage.Root.Mkdir("content", 0700); err != nil {
			return err
		}
		if err := stage.Root.WriteFile("content/file", []byte("owned"), 0600); err != nil {
			return err
		}
		root, reused, err := tx.Publish(stage, record)
		if err != nil {
			return err
		}
		defer root.Close()
		if reused {
			t.Fatal("first publish reused")
		}
		return nil
	})
	if err != nil || committed {
		t.Fatalf("publication committed selection: %v %v", committed, err)
	}
	if _, err := os.Stat(filepath.Join(project, ".foxharness", "packages.json")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("selection fabricated: %v", err)
	}
	if _, err := os.Stat(filepath.Join(project, ".foxharness", "package-cache", record.Name, record.Generation, "file")); err != nil {
		t.Fatal(err)
	}
}

/* TestStagingRejectsReplacement prevents cleanup through a substituted link. */
func TestStagingRejectsReplacement(t *testing.T) {
	stores, _, project := storeFixture(t)
	outside := t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "keep"), []byte("source"), 0600); err != nil {
		t.Fatal(err)
	}
	_, err := stores.Update(context.Background(), agent.ScopeProject, func(tx *Transaction) error {
		stage, err := tx.NewStage()
		if err != nil {
			return err
		}
		path := filepath.Join(project, ".foxharness", "package-staging", stage.name)
		if err := os.Rename(path, path+"-original"); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(outside, path); err != nil {
			t.Fatal(err)
		}
		return stage.Close()
	})
	if err == nil {
		t.Fatal("replaced staging accepted")
	}
	if _, err := os.Stat(filepath.Join(outside, "keep")); err != nil {
		t.Fatal("external content deleted", err)
	}
}
