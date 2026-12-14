package packageconfig

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/Zts0hg/foxharness/agent"
)

/* TestDigestUsesOpenedRoot keeps metadata bound to the same directory as the bytes. */
func TestDigestUsesOpenedRoot(t *testing.T) {
	base := t.TempDir()
	path := filepath.Join(base, "source")
	if err := os.Mkdir(path, 0700); err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(path)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	if err := root.WriteFile("file", []byte("original"), 0600); err != nil {
		t.Fatal(err)
	}
	want, err := ContentDigest(t.Context(), root)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(path, filepath.Join(base, "moved")); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(path, 0700); err != nil {
		t.Fatal(err)
	}
	if got, err := ContentDigest(t.Context(), root); err != nil || got != want {
		t.Fatalf("digest after rename = %q, %v, want %q", got, err, want)
	}
}

/* checkPackageRootName verifies the path given to external programs identifies the opened directory. */
func checkPackageRootName(t *testing.T, root *os.Root) {
	t.Helper()
	opened, err := root.Stat(".")
	if err != nil {
		t.Fatal(err)
	}
	named, err := os.Stat(root.Name())
	if err != nil || !filepath.IsAbs(root.Name()) || !os.SameFile(named, opened) {
		t.Fatalf("unexpected package root name %q, stat error %v", root.Name(), err)
	}
}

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
		checkPackageRootName(t, stage.Root)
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
		checkPackageRootName(t, root)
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
