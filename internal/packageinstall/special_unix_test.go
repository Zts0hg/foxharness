//go:build unix

package packageinstall

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Zts0hg/foxharness/agent"
	"golang.org/x/sys/unix"
)

/* TestAcquireRejectsSpecialFiles covers T010-S03 without opening a blocking FIFO. */
func TestAcquireRejectsSpecialFiles(t *testing.T) {
	source := t.TempDir()
	sourceFixture(t, source)
	if err := unix.Mkfifo(filepath.Join(source, "fifo"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := acquireFixture(t, Acquirer{}, agent.PackageSource{Kind: agent.SourceLocal, Path: source}); err == nil {
		t.Fatal("special source accepted")
	}
	root, err := os.OpenRoot(source)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	if f, err := openRegular(root, "fifo"); err == nil {
		f.Close()
		t.Fatal("FIFO accepted by regular opener")
	}
}
