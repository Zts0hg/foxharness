//go:build darwin || dragonfly || freebsd || illumos || linux || netbsd || openbsd || solaris || windows

package packageconfig

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

/* TestLeaseProcessHelper holds only an OS lease until its parent releases it. */
func TestLeaseProcessHelper(t *testing.T) {
	if os.Getenv("VULPINE_PACKAGE_LOCK_HELPER") != "1" {
		return
	}
	root, err := os.OpenRoot(os.Getenv("VULPINE_PACKAGE_LOCK_ROOT"))
	if err != nil {
		os.Exit(2)
	}
	lock, _, err := generationLease(context.Background(), root, "sample", testRecord("1.0.0", "a").Generation, true, true)
	if err != nil {
		os.Exit(3)
	}
	fmt.Fprintln(os.Stdout, "locked")
	bufio.NewReader(os.Stdin).ReadByte()
	runtime.KeepAlive(lock)
	/* Intentional process exit without cleanup proves OS ownership release. */
	os.Exit(0)
}

/* TestGenerationLeaseReleasedByProcessExit covers T009-S04 without PID guesses. */
func TestGenerationLeaseReleasedByProcessExit(t *testing.T) {
	dir := t.TempDir()
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestLeaseProcessHelper$")
	cmd.Env = append(os.Environ(), "VULPINE_PACKAGE_LOCK_HELPER=1", "VULPINE_PACKAGE_LOCK_ROOT="+dir)
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	input, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer input.Close()
	line, err := bufio.NewReader(out).ReadString('\n')
	if err != nil || line != "locked\n" {
		input.Close()
		cmd.Wait()
		t.Fatalf("child ready=%q/%v", line, err)
	}
	_, busy, err := generationLease(ctx, root, "sample", testRecord("1.0.0", "a").Generation, false, false)
	if err != nil || !busy {
		input.Close()
		cmd.Wait()
		t.Fatalf("live process lease=%v/%v", busy, err)
	}
	input.Close()
	if err := cmd.Wait(); err != nil {
		t.Fatal(err)
	}
	lock, busy, err := generationLease(ctx, root, "sample", testRecord("1.0.0", "a").Generation, false, false)
	if err != nil || busy {
		t.Fatalf("exited process lease=%v/%v", busy, err)
	}
	defer lock.Close()
	if _, err := os.Stat(filepath.Join(dir, "package-leases", "sample", testRecord("1.0.0", "a").Generation+".lock")); err != nil {
		t.Fatal("stable lock file was deleted", err)
	}
}
