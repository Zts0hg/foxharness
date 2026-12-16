package checkpoint

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Zts0hg/foxharness/internal/testsupport/hermetic"
)

/* TestPlanPrivateCheckpoint guards snapshots and aliases changed after tracking. */
func TestPlanPrivateCheckpoint(t *testing.T) {
	cp := newTestCheckpointer(t)
	dir := t.TempDir()
	store := filepath.Join(dir, ".foxharness", "chatgpt", "accounts.json")
	if err := os.MkdirAll(filepath.Dir(store), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(store, []byte("secret-fixture"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := cp.TrackEdit(store, "denied"); err == nil || cp.state.TrackedFiles[store] {
		t.Error("private file tracked")
	}
	alias := writeCheckpointTestFile(t, dir, "alias", []byte("ordinary"), 0600)
	if err := cp.TrackEdit(alias, "normal"); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(alias); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(store, alias); err != nil {
		t.Skip(err)
	}
	if paths, err := cp.Rewind("normal"); err != nil || len(paths) != 0 {
		t.Error(paths, err)
	}
	if data, err := os.ReadFile(store); err != nil || string(data) != "secret-fixture" {
		t.Error("rewind wrote account file")
	}
}

/* TestPlanCheckpointCopy checks content before opening the destination for writing. */
func TestPlanCheckpointCopy(t *testing.T) {
	dir := t.TempDir()
	cp := newTestCheckpointer(t)
	for _, raw := range []string{hermetic.ChatGPTStore, "FoxHarness-ChatGPT-DPAPI-v1\x00synthetic"} {
		src := writeCheckpointTestFile(t, dir, "src", []byte(raw), 0600)
		dst := writeCheckpointTestFile(t, dir, "dst", []byte("prior"), 0600)
		if err := cp.TrackEdit(src, "x"); err == nil {
			t.Error("copied account dump")
		}
		if err := cp.fs.CopyFile(dst, src, 0600); err == nil {
			t.Error("restored account dump")
		}
		if string(readCheckpointTestFile(t, dst)) != "prior" {
			t.Error("truncated destination")
		}
	}
}

/* TestPlanPublicBackup checks both a complete example and a split buffer. */
func TestPlanPublicBackup(t *testing.T) {
	cp := newTestCheckpointer(t)
	d := t.TempDir()
	for _, padding := range []int{0, 65514} {
		content := strings.Repeat(" ", padding) + `{
  "Access": "read",
  "Refresh": "daily"
}`
		src := writeCheckpointTestFile(t, d, "sample", []byte(content), 0600)
		dst := filepath.Join(d, "copy")
		if err := cp.fs.CopyFile(dst, src, 0600); err != nil || string(readCheckpointTestFile(t, dst)) != content {
			t.Error("ordinary document rejected", err)
		}
	}
}
