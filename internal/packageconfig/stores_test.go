package packageconfig

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Zts0hg/foxharness/agent"
)

/* TestSnapshotCanReleaseRejectedSelection permits cleanup without closing other packages. */
func TestSnapshotCanReleaseRejectedSelection(t *testing.T) {
	stores, _, project := storeFixture(t)
	record := testRecord("1.0.0", "a")
	publishFixture(t, project, record)
	selectFixture(t, stores, agent.ScopeProject, record)
	snapshot, err := stores.SnapshotLeased(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer snapshot.Close()
	if err := snapshot.Release(record.Name); err != nil {
		t.Fatal(err)
	}
	if _, err := stores.Update(context.Background(), agent.ScopeProject, func(tx *Transaction) error { return tx.Remove(record.Name) }); err != nil {
		t.Fatal(err)
	}
	if _, err := stores.Update(context.Background(), agent.ScopeProject, func(tx *Transaction) error {
		busy, err := tx.RemoveGeneration(record.Name, record.Generation)
		if busy {
			t.Error("rejected selection remained leased")
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
}

/* testRecord provides a valid selection independent of source acquisition. */
func testRecord(version, digit string) Record {
	return Record{Name: "sample", Version: version, Generation: strings.Repeat(digit, 64), Source: agent.PackageSource{Kind: agent.SourceLocal, Path: "/original/developer/source"}}
}

/* storeFixture binds distinct temporary scopes without touching real user state. */
func storeFixture(t *testing.T) (*Stores, string, string) {
	t.Helper()
	home, project := t.TempDir(), t.TempDir()
	stores, err := OpenStores(home, project)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := stores.Close(); err != nil {
			t.Error(err)
		}
	})
	return stores, home, project
}

/* publishFixture creates only test-owned generation content. */
func publishFixture(t *testing.T, base string, record Record) string {
	t.Helper()
	dir := filepath.Join(base, ".foxharness", "package-cache", record.Name, record.Generation)
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "fixture"), []byte(record.Version), 0600); err != nil {
		t.Fatal(err)
	}
	return dir
}

/* selectFixture atomically selects a test-owned generation. */
func selectFixture(t *testing.T, stores *Stores, scope agent.Scope, record Record) {
	t.Helper()
	committed, err := stores.Update(context.Background(), scope, func(tx *Transaction) error { return tx.Select(record) })
	if err != nil || !committed {
		t.Fatalf("selection committed=%v error=%v", committed, err)
	}
}

/* TestStoresScopePrecedenceAndMetadata covers T009-S01 whole-record selection. */
func TestStoresScopePrecedenceAndMetadata(t *testing.T) {
	stores, home, project := storeFixture(t)
	user, local := testRecord("1.0.0", "a"), testRecord("2.0.0", "b")
	publishFixture(t, home, user)
	publishFixture(t, project, local)
	selectFixture(t, stores, agent.ScopeUser, user)
	path := filepath.Join(home, ".foxharness", "packages.json")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	doc["other"] = map[string]any{"preserve": true}
	entry := doc["packages"].(map[string]any)["sample"].(map[string]any)
	entry["annotation"] = "keep"
	entry["source"].(map[string]any)["metadata"] = "keep too"
	raw, _ = json.Marshal(doc)
	if err := os.WriteFile(path, raw, 0600); err != nil {
		t.Fatal(err)
	}
	selectFixture(t, stores, agent.ScopeUser, user)
	raw, _ = os.ReadFile(path)
	if !strings.Contains(string(raw), `"annotation":"keep"`) || !strings.Contains(string(raw), `"metadata":"keep too"`) || !strings.Contains(string(raw), `"other"`) {
		t.Fatalf("lost metadata: %s", raw)
	}
	selectFixture(t, stores, agent.ScopeProject, local)
	snapshot, err := stores.SnapshotLeased(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer snapshot.Close()
	if len(snapshot.Selections) != 1 {
		t.Fatalf("selections=%+v", snapshot.Selections)
	}
	got := snapshot.Selections[0]
	if got.Err != nil || got.Scope != agent.ScopeProject || got.Record.Generation != local.Generation || got.Root == nil {
		t.Fatalf("selection=%+v", got)
	}
	data, err := got.Root.ReadFile("fixture")
	if err != nil || string(data) != "2.0.0" {
		t.Fatalf("content=%s err=%v", data, err)
	}
}

/* TestProjectRootResolution covers T009-S02 Git marker and explicit selection. */
func TestProjectRootResolution(t *testing.T) {
	base := t.TempDir()
	nested := filepath.Join(base, "a", "b")
	if err := os.MkdirAll(nested, 0700); err != nil {
		t.Fatal(err)
	}
	got, err := ResolveProjectRoot(nested, "")
	if err != nil || got != nested {
		t.Fatalf("outside git=%s/%v", got, err)
	}
	if err := os.WriteFile(filepath.Join(base, ".git"), []byte("gitdir: somewhere"), 0600); err != nil {
		t.Fatal(err)
	}
	got, err = ResolveProjectRoot(nested, "")
	if err != nil || got != base {
		t.Fatalf("marker=%s/%v", got, err)
	}
	if err := os.Mkdir(filepath.Join(base, "a", ".git"), 0700); err != nil {
		t.Fatal(err)
	}
	got, err = ResolveProjectRoot(nested, "")
	if err != nil || got != filepath.Dir(nested) {
		t.Fatalf("nearest marker=%s/%v", got, err)
	}
	got, err = ResolveProjectRoot(nested, base)
	if err != nil || got != base {
		t.Fatalf("explicit=%s/%v", got, err)
	}
}

/* TestProjectRootThroughDirectoryLink checks the physical worktree's ancestors and explicit overrides. */
func TestProjectRootThroughDirectoryLink(t *testing.T) {
	project, other := t.TempDir(), t.TempDir()
	subdir := filepath.Join(project, "src")
	if err := os.Mkdir(subdir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(project, ".git"), []byte("gitdir: somewhere"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(other, ".git"), 0700); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(other, "linked")
	if err := os.Symlink(subdir, link); err != nil {
		t.Fatal(err)
	}
	root, err := ResolveProjectRoot(link, "")
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.Stat(root)
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.Stat(project)
	if err != nil || !os.SameFile(got, want) {
		t.Fatalf("selected %q through %q, want project %q: %v", root, link, project, err)
	}
	if root, err := ResolveProjectRoot(link, other); err != nil || root != other {
		t.Fatalf("explicit project = %q, %v", root, err)
	}
}

/* TestInvalidProjectSelectionNeverFallsBack covers T009-S03 rejected shadows. */
func TestInvalidProjectSelectionNeverFallsBack(t *testing.T) {
	stores, home, project := storeFixture(t)
	user := testRecord("1.0.0", "a")
	publishFixture(t, home, user)
	selectFixture(t, stores, agent.ScopeUser, user)
	if err := os.MkdirAll(filepath.Join(project, ".foxharness"), 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(project, ".foxharness", "packages.json")
	if err := os.WriteFile(path, []byte(`{"formatVersion":1,"packages":{"sample":{"generation":"../escape"}}}`), 0600); err != nil {
		t.Fatal(err)
	}
	snapshot, err := stores.SnapshotLeased(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(snapshot.Selections) != 1 || snapshot.Selections[0].Scope != agent.ScopeProject || snapshot.Selections[0].Err == nil || snapshot.Selections[0].Root != nil {
		t.Fatalf("invalid shadow=%+v", snapshot.Selections)
	}
	if err := snapshot.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(`{"packages":`), 0600); err != nil {
		t.Fatal(err)
	}
	if snapshot, err := stores.SnapshotLeased(context.Background()); err == nil || snapshot != nil {
		t.Fatalf("malformed document fell back: %+v/%v", snapshot, err)
	}
}

/* TestStoreMutationFailureRetainsSelection covers T009-S03 precommit failure. */
func TestStoreMutationFailureRetainsSelection(t *testing.T) {
	stores, _, project := storeFixture(t)
	old := testRecord("1.0.0", "a")
	selectFixture(t, stores, agent.ScopeProject, old)
	path := filepath.Join(project, ".foxharness", "packages.json")
	before, _ := os.ReadFile(path)
	marker := errors.New("injected candidate failure")
	committed, err := stores.Update(context.Background(), agent.ScopeProject, func(tx *Transaction) error {
		if err := tx.Select(testRecord("2.0.0", "b")); err != nil {
			return err
		}
		return marker
	})
	if committed || !errors.Is(err, marker) {
		t.Fatalf("result=%v/%v", committed, err)
	}
	after, _ := os.ReadFile(path)
	if string(after) != string(before) {
		t.Fatal("failed callback replaced record")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	committed, err = stores.Update(ctx, agent.ScopeProject, func(*Transaction) error { t.Fatal("cancelled mutation entered"); return nil })
	if committed || !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled mutation=%v/%v", committed, err)
	}
}

/* TestGenerationLeasePreventsCleanup covers T009-S04 generation ownership. */
func TestGenerationLeasePreventsCleanup(t *testing.T) {
	stores, _, project := storeFixture(t)
	old := testRecord("1.0.0", "a")
	dir := publishFixture(t, project, old)
	selectFixture(t, stores, agent.ScopeProject, old)
	snapshot, err := stores.SnapshotLeased(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer snapshot.Close()
	selectFixture(t, stores, agent.ScopeProject, testRecord("2.0.0", "b"))
	cleanup := func(wantBusy bool) {
		t.Helper()
		_, err := stores.Update(context.Background(), agent.ScopeProject, func(tx *Transaction) error {
			busy, err := tx.RemoveGeneration(old.Name, old.Generation)
			if busy != wantBusy {
				t.Errorf("busy=%v want=%v", busy, wantBusy)
			}
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	cleanup(true)
	if _, err := os.Stat(dir); err != nil {
		t.Fatal("leased content deleted", err)
	}
	if err := snapshot.Close(); err != nil {
		t.Fatal(err)
	}
	cleanup(false)
	if _, err := os.Stat(dir); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("unleased generation remains: %v", err)
	}
}

/* TestStoresSameAuthorityAndAbsentScope prevents self-deadlock and read-side writes. */
func TestStoresSameAuthorityAndAbsentScope(t *testing.T) {
	base := t.TempDir()
	stores, err := OpenStores(base, base)
	if err != nil {
		t.Fatal(err)
	}
	defer stores.Close()
	snapshot, err := stores.SnapshotLeased(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	snapshot.Close()
	if _, err := os.Stat(filepath.Join(base, ".foxharness")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("empty discovery mutated scope: %v", err)
	}
	record := testRecord("1.0.0", "a")
	publishFixture(t, base, record)
	selectFixture(t, stores, agent.ScopeUser, record)
	snapshot, err = stores.SnapshotLeased(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer snapshot.Close()
	if len(snapshot.Selections) != 1 || snapshot.Selections[0].Scope != agent.ScopeUser {
		t.Fatalf("same authority=%+v", snapshot.Selections)
	}
}

/* TestStoresRejectSymlinkAuthorities covers T009-S05 configuration confinement. */
func TestStoresRejectSymlinkAuthorities(t *testing.T) {
	for _, name := range []string{"scope", "record", "lock", "generation", "lease"} {
		t.Run(name, func(t *testing.T) {
			stores, _, project := storeFixture(t)
			record := testRecord("1.0.0", "a")
			generation := publishFixture(t, project, record)
			selectFixture(t, stores, agent.ScopeProject, record)
			outside := t.TempDir()
			target := filepath.Join(project, ".foxharness")
			switch name {
			case "record":
				target = filepath.Join(target, "packages.json")
			case "lock":
				target = filepath.Join(target, "packages.lock")
			case "generation":
				target = generation
			case "lease":
				target = filepath.Join(target, "package-leases", record.Name, record.Generation+".lock")
				if err := os.MkdirAll(filepath.Dir(target), 0700); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.RemoveAll(target); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(outside, target); err != nil {
				t.Fatal(err)
			}
			snapshot, err := stores.SnapshotLeased(context.Background())
			if snapshot != nil {
				defer snapshot.Close()
			}
			if err == nil && (snapshot == nil || len(snapshot.Selections) == 0 || snapshot.Selections[0].Err == nil) {
				t.Fatalf("symlink authority accepted: %+v/%v", snapshot, err)
			}
		})
	}
}
