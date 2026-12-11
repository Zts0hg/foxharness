//go:build unix

package packageconfig

import (
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/unix"
)

/* TestStoreRejectsSpecialOpenedObjects covers FIFO checks without a blocking open. */
func TestStoreRejectsSpecialOpenedObjects(t *testing.T) {
	dir := t.TempDir()
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	if err := unix.Mkfifo(filepath.Join(dir, "fifo"), 0600); err != nil {
		t.Fatal(err)
	}
	if f, err := openStoreFile(root, "fifo", os.O_RDONLY); err == nil {
		f.Close()
		t.Fatal("FIFO accepted as store authority")
	}
	f, err := root.OpenFile("fifo", os.O_RDONLY|unix.O_NONBLOCK, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := verifyStoreFile(root, "fifo", f); err == nil {
		t.Fatal("opened FIFO accepted")
	}
}
