package tuipreview

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

func TestLaunchConditions(t *testing.T) {
	root := t.TempDir()
	for _, tc := range []struct {
		platform string
		terminal bool
		fragment string
	}{
		{"linux", true, "macOS"}, {"darwin", false, "terminal"}, {"darwin", true, "source"},
	} {
		if err := prerequisites(root, tc.platform, tc.terminal); err == nil || !strings.Contains(err.Error(), tc.fragment) {
			t.Fatalf("S4.1: %v", err)
		}
	}
	if err := prerequisites("../..", "darwin", true); err != nil {
		t.Fatal(err)
	}
}

func TestResume(t *testing.T) {
	c := example()
	choose(c, "tools expanded")
	choose(c, "theme mono")
	choose(c, "status activity")
	press(c, tea.KeySpace)
	if !c.playing || c.sel.Scene != "tools" || c.sel.Step != "expanded" {
		t.Fatal(c.sel)
	}
	_, cmd := c.Update(replace{"r2"})
	if cmd == nil || c.replacement != "r2" {
		t.Fatal("S4.2: no handoff")
	}
	current := resume{Selection: c.sel, Revision: c.replacement}
	data, err := json.Marshal(current)
	if err != nil || strings.Contains(string(data), "frame") || len(data) > 256 {
		t.Fatal(string(data), err)
	}
	var restored resume
	if err := json.Unmarshal(data, &restored); err != nil {
		t.Fatal(err)
	}
	next := newController(restored.Selection)
	next.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	if next.playing || next.View() != c.frame || next.sel != c.sel || next.menu || next.problem != "" {
		t.Fatal(next.sel, next.problem)
	}
	restored.Selection.Step = "removed"
	next = newController(restored.Selection)
	next.Update(tea.WindowSizeMsg{Width: 100, Height: 24})
	if !strings.Contains(next.problem, "removed") {
		t.Fatal("lost missing target")
	}
	choose(next, "tools success")
	if next.problem != "" {
		t.Fatal(next.problem)
	}
}

func TestInstanceLifecycle(t *testing.T) {
	root := t.TempDir()
	var dirs []string
	sentinel := errors.New("worker failed")
	err := withInstance(root, func(dir string) error {
		dirs = append(dirs, dir)
		return withInstance(root, func(other string) error {
			dirs = append(dirs, other)
			if other == dir {
				t.Fatal("shared work area")
			}
			if runtime.GOOS != "windows" {
				for _, path := range dirs {
					fi, err := os.Stat(path)
					if err != nil || fi.Mode().Perm()&0077 != 0 {
						t.Fatal("non-private directory")
					}
				}
			}
			if err := os.WriteFile(filepath.Join(dir, "partial"), []byte("bad executable"), 0600); err != nil {
				t.Fatal(err)
			}
			if _, err := runChild(context.Background(), filepath.Join(dir, "partial"), launch{}); err == nil {
				t.Fatal("child start failure lost")
			}
			return sentinel
		})
	})
	if !errors.Is(err, sentinel) {
		t.Fatal(err)
	}
	for _, dir := range dirs {
		if _, err := os.Stat(dir); !os.IsNotExist(err) {
			t.Fatal("S4.3: leaked directory")
		}
	}
}

func TestEditsDuringAdoption(t *testing.T) {
	previous := resume{Revision: "old"}
	next := resume{Revision: "ready", Selection: selection{Scene: "login", Step: "menu"}}
	for _, rev := range []string{"ready", "latest"} {
		state, adopt := adoption(previous, next, rev)
		if state.Selection != next.Selection || adopt != (rev == "ready") {
			t.Fatal(state, adopt)
		}
		if !adopt && state.Revision != "old" {
			t.Fatal("lost pending revision")
		}
	}
}

func TestAdoptionPreservesFocus(t *testing.T) {
	c := example()
	choose(c, "editor cursor")
	c.Update(tea.BlurMsg{})
	c.Update(replace{"ready"})
	data, err := json.Marshal(c.handoff())
	if err != nil {
		t.Fatal(err)
	}
	var next resume
	if err := json.Unmarshal(data, &next); err != nil {
		t.Fatal(err)
	}
	for _, current := range []string{"ready", "latest"} {
		got, _ := adoption(resume{Revision: "previous"}, next, current)
		restored := got.controller()
		restored.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
		if !restored.opts.Blurred || restored.View() != c.View() {
			t.Errorf("lost blur at %s", current)
		}
		restored.Update(tea.FocusMsg{})
		if restored.opts.Blurred {
			t.Fatal("did not regain focus")
		}
	}
}

func TestBuildStopsOnWorkerFailure(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("uses the macOS worker pipes")
	}
	root := t.TempDir()
	t.Chdir(root)
	t.Setenv("PATH", root+string(os.PathListSeparator)+os.Getenv("PATH"))
	fixture := func(name, body string) string {
		file := filepath.Join(root, name)
		if err := os.WriteFile(file, []byte("#!/bin/sh\n"+body), 0700); err != nil {
			t.Fatal(err)
		}
		return file
	}
	t.Setenv("WORKER_ROOT", root)
	fixture("go", "pwd -P > \"$WORKER_ROOT/captured\"\ntouch \"$WORKER_ROOT/ready\"\nsleep 2\ntouch \"$WORKER_ROOT/leaked\"\n")
	exe := fixture("worker", "read -r start <&3 || exit 21\nwhile [ ! -f ready ]; do sleep 0.05; done\nexit 23\n")
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	_, err := runChild(ctx, exe, launch{Output: filepath.Join(root, "candidate")})
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 23 {
		t.Fatalf("worker did not fail during a build: %v", err)
	}
	if _, err := os.Stat("ready"); err != nil {
		t.Fatal(err)
	}
	time.Sleep(2100 * time.Millisecond)
	if _, err := os.Stat("leaked"); !os.IsNotExist(err) {
		t.Fatal("compiler outlived worker and supervisor")
	}
	t.Setenv("CAPTURE", filepath.Join(root, "captured"))
	checkSnapshotCleanup(t)
	dirs, err := filepath.Glob(filepath.Join(root, "compile-*"))
	if err != nil || len(dirs) != 0 {
		t.Fatalf("compiler scratch %v: %v", dirs, err)
	}
}

func TestFallbackFeedback(t *testing.T) {
	state := fallbackState(errors.New("first compile blocked\x1b[2J" + strings.Repeat("x", 12000)))
	data, err := json.Marshal(state)
	if err != nil || len(data) > 4096 {
		t.Fatalf("unbounded fallback: %d, %v", len(data), err)
	}
	var wire resume
	if err := json.Unmarshal(data, &wire); err != nil {
		t.Fatal(err)
	}
	c := wire.controller()
	c.Update(tea.WindowSizeMsg{Width: 110, Height: 34})
	if !strings.Contains(c.View(), "STALE") || !strings.Contains(c.stale, "first compile") || strings.Contains(c.stale, "\x1b") || wire.Revision != "" {
		t.Fatal("missing initial failure")
	}
	c.Update(replace{"updated"})
	if c.handoff().controller().stale != "" {
		t.Error("retained failure after success")
	}
}

func TestPackageChangesDuringHandoff(t *testing.T) {
	w := snapshotCompiler(t, "")
	var candidate buildResult
	w.emit = func(r buildResult) { candidate = r }
	for range 2 {
		w.poll(context.Background())
	}
	if candidate.err != nil || candidate.inputs == "" {
		t.Fatal("missing candidate")
	}
	next := resume{Revision: candidate.revision, inputs: candidate.inputs}
	old := resume{Revision: "old"}
	if _, ok := checkedAdoption(old, next); !ok {
		t.Fatal("stable snapshot rejected")
	}
	if err := os.WriteFile("internal/tui/pkg_test.go", []byte("package conflict"), 0600); err != nil {
		t.Fatal(err)
	}
	if state, ok := checkedAdoption(old, next); ok || state.Revision != "old" {
		t.Fatal("adopted changed test input")
	}
}
