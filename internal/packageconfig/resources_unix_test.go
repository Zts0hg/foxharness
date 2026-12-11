//go:build unix

package packageconfig

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

/*
TestValidateResourcesRejectsFIFOWithoutBlocking checks the opened resource type.
*/
func TestValidateResourcesRejectsFIFOWithoutBlocking(t *testing.T) {
	directory, manifest := resourceFixture(t)
	target := filepath.Join(directory, "skills/explain/SKILL.md")
	if err := os.Remove(target); err != nil {
		t.Fatal(err)
	}
	if err := syscall.Mkfifo(target, 0o600); err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(directory)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	completed := make(chan error, 1)
	go func() { completed <- ValidateResources(root, manifest) }()
	select {
	case err := <-completed:
		if err == nil {
			t.Fatal("FIFO accepted as a regular resource")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("resource validation blocked opening a FIFO")
	}
}
