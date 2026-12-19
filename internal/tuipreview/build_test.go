package tuipreview

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestBuildInputs(t *testing.T) {
	root := t.TempDir()
	scan := func() string {
		t.Helper()
		s, err := revision(root)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	for dir, pattern := range map[string]string{"internal/tui": "assets", "internal/packageconfig": "metaschema"} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0700); err != nil {
			t.Fatal(err)
		}
		source := "package test\nimport \"embed\"\n//go:embed " + pattern + "\nvar assets embed.FS\n"
		if err := os.WriteFile(filepath.Join(root, dir, "embed.go"), []byte(source), 0600); err != nil {
			t.Fatal(err)
		}
	}
	prev := scan()
	check := func(path string, want bool) {
		t.Helper()
		now := scan()
		if (now != prev) != want {
			t.Fatalf("S3.1 change detection for %s", path)
		}
		prev = now
	}
	for _, path := range []string{"go.mod", "go.sum", "internal/tui/view.go", "internal/tui/assets/font.woff2", "agent/agent.go", "cmd/tui-preview/main.go", "internal/packageconfig/metaschema/foo.json", "internal/tui/view.go"} {
		file := filepath.Join(root, path)
		if err := os.MkdirAll(filepath.Dir(file), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(prev+"edit"), 0600); err != nil {
			t.Fatal(err)
		}
		check(path, true)
	}
	for _, path := range []string{".worktrees/tmp/internal/view.go", ".gocache/o.go", "internal/tui/view_test.go", "internal/tui/.scratch.go", "cmd/tui-preview/preview", "internal/tui/view.go~", ".git/config", "internal/tui/testdata/bad.go"} {
		file := filepath.Join(root, path)
		if err := os.MkdirAll(filepath.Dir(file), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte("tmp"), 0600); err != nil {
			t.Fatal(err)
		}
		check(path, false)
	}
	a, b := filepath.Join(root, "internal/tui/view.go"), filepath.Join(root, "internal/tui/style.go")
	if err := os.Rename(a, b); err != nil {
		t.Fatal(err)
	}
	check("rename", true)
	if err := os.Remove(b); err != nil {
		t.Fatal(err)
	}
	check("removal", true)
}

func TestLatestBuild(t *testing.T) {
	t.Run("S3.2", func(t *testing.T) {
		current := "one"
		var builds, published []string
		w := watcher{scan: func() (string, error) { return current, nil }, baseline: "initial"}
		w.build = func(_ context.Context, result *buildResult) error {
			builds = append(builds, current)
			if result.generation == 1 {
				current = "newer"
				return errors.New("obsolete")
			}
			return nil
		}
		w.emit = func(r buildResult) { published = append(published, r.revision) }
		for _, s := range []string{"one", "two", "three", "three", "newer", "newer", "newer"} {
			current = s
			w.poll(context.Background())
		}
		if fmt.Sprint(builds) != "[three newer]" || fmt.Sprint(published) != "[newer]" {
			t.Fatalf("built %v published %v", builds, published)
		}
		current = "handoff"
		if w.current(buildResult{revision: "newer"}) {
			t.Fatal("accepted stale result during handoff")
		}
	})
	t.Run("S3.3", func(t *testing.T) {
		current := "broken"
		var results []buildResult
		w := watcher{scan: func() (string, error) { return current, nil }, build: func(_ context.Context, result *buildResult) error {
			if result.generation == 1 {
				return errors.New("syntax error")
			}
			return nil
		}, emit: func(r buildResult) { results = append(results, r) }}
		for _, s := range []string{"broken", "broken", "broken", "fixed", "fixed"} {
			current = s
			w.poll(context.Background())
		}
		if len(results) != 2 || results[0].err == nil || results[1].err != nil {
			t.Fatalf("%v", results)
		}
		if runtime.GOOS != "windows" {
			err := runBuild(context.Background(), exec.Command("sh", "-c", "printf 'syntax error\\n'; printf '%60000d' 0; exit 1"), t.TempDir())
			if err == nil || len(err.Error()) > 9000 || !strings.Contains(err.Error(), "syntax error") {
				t.Fatalf("unexpected build output %v", err)
			}
		}
	})
}

func TestBuildCancellation(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix process tree")
	}
	root := t.TempDir()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	cmd := exec.Command("sh", "-c", "(sleep 1; touch leaked) & touch ready; wait")
	cmd.Dir = root
	go func() { done <- runBuild(ctx, cmd, root) }()
	deadline := time.Now().Add(5 * time.Second)
	for {
		if _, err := os.Stat(filepath.Join(root, "ready")); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("build failed to start")
		}
		time.Sleep(10 * time.Millisecond)
	}
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("S3.4: %v", err)
		}
	case <-time.After(4 * time.Second):
		t.Fatal("build did not stop")
	}
	time.Sleep(1100 * time.Millisecond)
	if _, err := os.Stat(filepath.Join(root, "leaked")); !os.IsNotExist(err) {
		t.Fatal("orphaned build process")
	}
}

func TestEmbeddedInputs(t *testing.T) {
	root := t.TempDir()
	write := func(name, body string) string {
		p := filepath.Join(root, "internal/tui", name)
		if err := os.MkdirAll(filepath.Dir(p), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	write("theme.go", "package tui\nimport \"embed\"\n//go:embed prompt.txt \"with space/*.txt\" testdata/palette all:icons\nvar theme embed.FS\n")
	prev, err := revision(root)
	if err != nil {
		t.Fatal(err)
	}
	check := func(name string, changed bool) {
		t.Helper()
		next, err := revision(root)
		if err != nil || (prev != next) != changed {
			t.Errorf("%s: expected change %v, error %v", name, changed, err)
		}
		prev = next
	}
	for _, name := range []string{"prompt.txt", "with space/a.txt", "testdata/palette/light", "icons/_outline"} {
		p := write(name, "A")
		check("create "+name, true)
		write(name, "B")
		check("edit "+name, true)
		if err := os.Rename(p, p+".old"); err != nil {
			t.Fatal(err)
		}
		check("rename "+name, true)
		if err := os.Remove(p + ".old"); err != nil {
			t.Fatal(err)
		}
		check("delete "+name, strings.HasPrefix(name, "testdata/") || strings.HasPrefix(name, "icons/"))
		write(name, "C")
		check("restore "+name, true)
	}
	write("testdata/other", "scratch")
	check("unrelated", false)
	write("with space/a.log", "generated")
	check("unmatched", false)
}

func TestCompilerScratch(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix build fixture")
	}
	for _, mode := range []string{"success", "failure", "timeout", "quit"} {
		t.Run(mode, func(t *testing.T) {
			instance, external := t.TempDir(), t.TempDir()
			t.Setenv("GOTMPDIR", external)
			t.Setenv("TEST_MODE", mode)
			t.Setenv("MARKER", filepath.Join(external, "path"))
			cmd := exec.Command("sh", "-c", `
			set -eu
			mkdir "$GOTMPDIR/go-build-test"
			echo "$GOTMPDIR/go-build-test" > "$MARKER"
			case "$TEST_MODE" in
				failure) exit 1 ;;
				success) exit 0 ;;
				*) sleep 12 ;;
			esac`)
			cmd.Dir = instance
			timeout := 5 * time.Second
			if mode == "timeout" {
				timeout = 800 * time.Millisecond
			}
			ctx, cancel := context.WithTimeout(context.Background(), timeout)
			defer cancel()
			done := make(chan error, 1)
			go func() { done <- runBuild(ctx, cmd, instance) }()
			var name string
			for ctx.Err() == nil {
				if path, _ := os.ReadFile(os.Getenv("MARKER")); len(path) > 0 {
					name = strings.TrimSpace(string(path))
					break
				}
				time.Sleep(10 * time.Millisecond)
			}
			if mode == "quit" {
				cancel()
			}
			err := <-done
			if name == "" || (err == nil) != (mode == "success") || mode == "quit" && !errors.Is(err, context.Canceled) || mode == "timeout" && !errors.Is(err, context.DeadlineExceeded) {
				t.Fatal(mode, err, name)
			}
			if _, err := os.Stat(name); !os.IsNotExist(err) || !strings.HasPrefix(name, instance+string(os.PathSeparator)) {
				t.Fatalf("unowned or remaining scratch %s", name)
			}
		})
	}
}

func TestInitialBuild(t *testing.T) {
	current := "A"
	var built []string
	w := watcher{scan: func() (string, error) { return current, nil }}
	w.build = func(_ context.Context, result *buildResult) error {
		built = append(built, current)
		if result.generation == 1 {
			current = "B"
			return errors.New("obsolete build")
		}
		return nil
	}
	rev, err := w.initial(context.Background())
	if err != nil || rev != "B" || fmt.Sprint(built) != "[A B]" {
		t.Fatal(rev, err, built)
	}
	failure := errors.New("syntax")
	w.build = func(context.Context, *buildResult) error { return failure }
	if _, err = w.initial(context.Background()); !errors.Is(err, failure) {
		t.Fatal("lost initial error", err)
	}
}

func TestModuleInputs(t *testing.T) {
	t.Setenv("GOFLAGS", "-tags=design")
	root := t.TempDir()
	write := func(name, body string) string {
		p := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(p), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	write("go.mod", "module preview.test\n")
	write("internal/tui/view.go", "package tui\nimport _ \"preview.test/assets\"\n")
	write("assets/theme.go", "package assets\nimport _ \"embed\"\n//go:embed palette.txt\nvar Palette string\n")
	write("internal/tui/tagged.go", "//go:build design\n\npackage tui\nimport _ \"embed\"\n//go:embed accent.txt\nvar Accent string\n")
	write("unrelated/.git", "gitdir: ../private")
	write("nested/go.mod", "module nested.test\n")
	old, err := revision(root)
	if err != nil {
		t.Fatal(err)
	}
	check := func(name string, changed bool) {
		next, err := revision(root)
		if err != nil || changed != (old != next) {
			t.Errorf("%s change=%t err=%v", name, old != next, err)
		}
		old = next
	}
	for _, name := range []string{"assets/palette.txt", "internal/tui/accent.txt", "assets/style.go", "vulpine-tui-preview-palette/colors.go"} {
		p := write(name, "package assets")
		check(name, true)
		write(name, "package assets\n")
		check(name, true)
		if err := os.Remove(p); err != nil {
			t.Fatal(err)
		}
		check(name, true)
		write(name, "package assets")
		check(name, true)
	}
	for _, name := range []string{"unrelated/file.go", "nested/file.go", ".git/metadata.go", "build/preview.bin", "assets/.draft.go"} {
		write(name, "ignored")
		check(name, false)
	}
}

func TestLinkedSource(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("requires source symlink support")
	}
	root := t.TempDir()
	pkg := filepath.Join(root, "internal", "tui")
	if err := os.MkdirAll(pkg, 0700); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(pkg, "theme.go")
	write := func(p, body string) {
		if err := os.WriteFile(p, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	point := func(target string) {
		if err := os.Remove(link); err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
		if err := os.Symlink(target, link); err != nil {
			t.Fatal(err)
		}
	}
	prev, err := revision(root)
	if err != nil {
		t.Fatal(err)
	}
	check := func(label string, want bool) {
		t.Helper()
		next, err := revision(root)
		if err != nil || (prev != next) != want {
			t.Errorf("%s expected change %t: %v", label, want, err)
		}
		prev = next
	}
	src := filepath.Join(pkg, "theme.go.in")
	write(src, "package tui\n")
	point("theme.go.in")
	check("link", true)
	write(src, "package tui\nconst Theme=1\n")
	check("content", true)
	other := filepath.Join(pkg, "other.in")
	write(other, "package tui\nconst Theme=2\n")
	point(other)
	check("retarget", true)
	if err := os.Remove(other); err != nil {
		t.Fatal(err)
	}
	check("dangling", true)
	if err := os.Remove(link); err != nil {
		t.Fatal(err)
	}
	check("delete unresolved link", true)
	point(other)
	check("add unresolved link", true)
	write(other, "package tui\n")
	check("restore", true)
	write(other, "package tui\nimport \"embed\"\n//go:embed palette.txt\nvar palette embed.FS\n")
	check("linked embed declaration", true)
	write(filepath.Join(pkg, "palette.txt"), "amber")
	check("asset relative to the link", true)
	if err := os.Remove(link); err != nil {
		t.Fatal(err)
	}
	check("remove", true)
	external := filepath.Join(t.TempDir(), "outside.in")
	write(external, "package outside")
	point(external)
	prev, err = revision(root)
	if err != nil {
		t.Fatal(err)
	}
	write(external, "sensitive material")
	check("outside", false)
}

func TestBrokenInputRecovery(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("requires source symlinks")
	}
	for _, tc := range []struct{ label, entry, target string }{
		{"dangling source", "theme.go", "missing.in"},
		{"direct embed link", "assets/extra.txt", "good.txt"},
		{"empty matched directory", "assets/empty.txt", ""},
		{"nested module", "assets/go.mod", ""},
	} {
		t.Run(tc.label, func(t *testing.T) {
			root := t.TempDir()
			if err := os.Mkdir(filepath.Join(root, "assets"), 0700); err != nil {
				t.Fatal(err)
			}
			write := func(name, body string) {
				t.Helper()
				if err := os.WriteFile(filepath.Join(root, name), []byte(body), 0600); err != nil {
					t.Fatal(err)
				}
			}
			write("view.go", "package tui\nimport \"embed\"\n//go:embed assets/*.txt\nvar theme embed.FS\n")
			write("assets/good.txt", "good")
			entry := filepath.Join(root, tc.entry)
			scan := func() (string, error) { return revision(root) }
			start, err := scan()
			if err != nil {
				t.Fatal(err)
			}
			var results []buildResult
			w := watcher{scan: scan, baseline: start, build: func(context.Context, *buildResult) error {
				if _, err := os.Lstat(entry); !os.IsNotExist(err) {
					return errors.New("invalid input")
				}
				return nil
			}, emit: func(r buildResult) { results = append(results, r) }}
			if tc.target != "" {
				err = os.Symlink(tc.target, entry)
			} else if tc.entry == "assets/go.mod" {
				write(tc.entry, "module example.test/embedded\n")
			} else {
				err = os.Mkdir(entry, 0700)
			}
			if err != nil {
				t.Fatal(err)
			}
			poll := func() {
				for range 3 {
					w.poll(context.Background())
				}
			}
			poll()
			if err := os.Remove(entry); err != nil {
				t.Fatal(err)
			}
			poll()
			if len(results) != 2 || results[0].err == nil || results[0].revision == start || results[1].err != nil || results[1].revision != start {
				t.Fatalf("expected a failed build and successful recovery after removal, got %+v", results)
			}
		})
	}
}

func TestFilesystemNames(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("requires source symlinks")
	}
	base := t.TempDir()
	root := filepath.Join(base, "Repo")
	if err := os.MkdirAll(filepath.Join(root, "Assets"), 0700); err != nil {
		t.Fatal(err)
	}
	write := func(path, body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(root, path), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("app.go", "package main\nimport \"embed\"\n//go:embed assets/Good.txt assets/*.css\nvar assets embed.FS\n")
	write("source.in", "package main\n")
	alias := filepath.Join(base, "repo")
	_, err := os.Stat(alias)
	fold := err == nil
	if !fold {
		if err := os.Mkdir(alias, 0700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(filepath.Join(alias, "source.in"), filepath.Join(root, "theme.go")); err != nil {
		t.Fatal(err)
	}
	previous, err := revision(root)
	if err != nil {
		t.Fatal(err)
	}
	check := func(path, body string, want bool) {
		t.Helper()
		if body == "" {
			if err := os.Remove(filepath.Join(root, path)); err != nil {
				t.Fatal(err)
			}
		} else {
			write(path, body)
		}
		next, err := revision(root)
		if err != nil || (next != previous) != want {
			t.Errorf("%s on case-folding=%v: expected change %v, got error %v", path, fold, want, err)
		}
		previous = next
	}
	check("source.in", "package main\nconst val=42\n", fold)
	check("Go.mod", "module example.test\n", fold)
	check("Assets/good.txt", "a", fold)
	check("Assets/good.txt", "b", fold)
	check("Assets/good.txt", "", fold)
	check("Assets/good.txt", "c", fold)
	check("Assets/color.css", "blue", fold)
	check("Assets/other.CSS", "red", false)
}

func TestRequireExecutable(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("developer command runs on macOS")
	}
	t.Setenv("GOWORK", "off")
	t.Setenv("GOPROXY", "off")
	t.Setenv("GOFLAGS", "")
	root := t.TempDir()
	t.Chdir(root)
	if err := os.MkdirAll("cmd/tui-preview", 0700); err != nil {
		t.Fatal(err)
	}
	write := func(path, body string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("go.mod", "module preview.test\n\ngo 1.25\n")
	const source = "cmd/tui-preview/main.go"
	const test = "cmd/tui-preview/main_test.go"
	write(source, "package preview\nfunc main(){}\n")
	write(test, "package preview\n")
	w := sourceWatcher(filepath.Join(t.TempDir(), "worker"))
	ctx := context.Background()
	if _, err := w.initial(ctx); err == nil {
		t.Error("accepted a library instead of the initial command")
	}
	var published []buildResult
	w.emit = func(r buildResult) { published = append(published, r) }
	poll := func() {
		for range 3 {
			w.poll(ctx)
		}
	}
	poll()
	write(source, "package main\nfunc main(){}\n")
	poll()
	write(test, "package main\n")
	poll()
	if len(published) != 3 || published[0].err == nil || published[1].err == nil || published[2].err != nil {
		t.Fatalf("expected invalid command, package conflict, and recovery, got %+v", published)
	}
}

func TestRetryInputError(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("requires test file links")
	}
	w := snapshotCompiler(t, "")
	const link = "loop_test.go"
	if err := os.Symlink(link, link); err != nil {
		t.Fatal(err)
	}
	var results []buildResult
	w.emit = func(r buildResult) { results = append(results, r) }
	poll := func() {
		for range 4 {
			w.poll(context.Background())
		}
	}
	poll()
	if err := os.Remove(link); err != nil {
		t.Fatal(err)
	}
	poll()
	if len(results) != 2 || results[0].err == nil || results[1].err != nil {
		t.Fatalf("lost test-only recovery after scan error: %+v", results)
	}
}

/*
The compiler shim mutates the developer checkout after capture, observes
only its own working tree and leaves an executable on success.
*/
func snapshotCompiler(t *testing.T, script string) watcher {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("requires a POSIX shell")
	}
	goTool, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("REAL_GO", goTool)
	root, bin := t.TempDir(), t.TempDir()
	t.Chdir(root)
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("CHECKOUT", root)
	t.Setenv("CANDIDATE", filepath.Join(bin, "candidate"))
	t.Setenv("CAPTURE", filepath.Join(bin, "capture"))
	if err := os.MkdirAll("internal/tui/testdata/palettes", 0700); err != nil {
		t.Fatal(err)
	}
	for file, data := range map[string]string{
		"go.mod":                    "module preview.test\n",
		"internal/tui/view.go":      "package tui\nimport \"embed\"\n//go:embed testdata/palettes/*.txt\nvar colors embed.FS\n",
		"internal/tui/view_test.go": "package tui\n",
		"internal/tui/testdata/palettes/default.txt": "amber",
		".vulpine/session":                           "ignored",
	} {
		if err := os.MkdirAll(filepath.Dir(file), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	body := "#!/bin/sh\nset -eu\nif test \"$1\" = work; then exec \"$REAL_GO\" \"$@\"; fi\npwd -P > \"$CAPTURE\"\n" + script + "\n: > \"$CANDIDATE\"\nchmod +x \"$CANDIDATE\"\n"
	if err := os.WriteFile(filepath.Join(bin, "go"), []byte(body), 0700); err != nil {
		t.Fatal(err)
	}
	return sourceWatcher(os.Getenv("CANDIDATE"))
}

func checkSnapshotCleanup(t *testing.T) {
	t.Helper()
	path, err := os.ReadFile(os.Getenv("CAPTURE"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(strings.TrimSpace(string(path))); !os.IsNotExist(err) {
		t.Fatalf("S6.4 compiler tree still exists: %s (%v)", path, err)
	}
}

func TestSnapshotContents(t *testing.T) {
	w := snapshotCompiler(t, `
test -f go.mod
test -f internal/tui/view_test.go
test -f internal/tui/view.go
test ! -e .vulpine/session
test ! -e internal/tui/testdata/unrelated
test -d internal/tui/testdata/palettes/empty.txt
test -f internal/tui/testdata/palettes/nested.txt/go.mod
test -L internal/tui/testdata/palettes/invalid.txt
test -L internal/tui/missing.go
test ! -e internal/tui/missing.go
test ! -e internal/tui/outside.go
printf changed > "$CHECKOUT/theme.in"
printf changed > "$CHECKOUT/internal/tui/testdata/palettes/default.txt"
test "$(cat internal/tui/theme.go)" = "package tui"
test "$(cat internal/tui/testdata/palettes/default.txt)" = amber
`)
	const base = "internal/tui/testdata/palettes/"
	for _, name := range []string{"empty.txt", "nested.txt"} {
		if err := os.Mkdir(base+name, 0700); err != nil {
			t.Fatal(err)
		}
	}
	other := filepath.Join(t.TempDir(), "outside")
	for name, value := range map[string]string{"theme.in": "package tui", "internal/tui/testdata/unrelated": "ignore", base + "nested.txt/go.mod": "module nested.test", other: "private"} {
		if err := os.WriteFile(name, []byte(value), 0600); err != nil {
			t.Fatal(err)
		}
	}
	for link, target := range map[string]string{"internal/tui/theme.go": "../../theme.in", "internal/tui/missing.go": "no.in", "internal/tui/outside.go": other, base + "invalid.txt": "default.txt"} {
		if err := os.Symlink(target, link); err != nil {
			t.Fatal(err)
		}
	}
	rev, err := w.scan()
	if err != nil {
		t.Fatal(err)
	}
	r := w.compile(context.Background(), rev)
	if w.current(r) || !r.superseded {
		t.Fatalf("S6.1/S6.3 did not discard changed checkout: %+v", r)
	}
	if _, err := os.Stat(os.Getenv("CANDIDATE")); err != nil {
		t.Fatalf("S6.1 private compiler failed: %v (%v)", err, r.err)
	}
	checkSnapshotCleanup(t)
}

func TestSnapshotRevision(t *testing.T) {
	for _, name := range []string{"brief.go", "brief_test.go", "go.work", "internal/tui/testdata/palettes/brief.txt"} {
		for _, bad := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/error=%t", name, bad), func(t *testing.T) {
				t.Setenv("BRIEF", name)
				script := ""
				if bad {
					script = "if test -f \"$BRIEF\"; then exit 1; fi"
				}
				w := snapshotCompiler(t, script)
				var results []buildResult
				w.emit = func(r buildResult) { results = append(results, r) }
				compile := w.build
				w.build = func(ctx context.Context, result *buildResult) error {
					if result.generation == 1 {
						if err := os.WriteFile(name, []byte("temporary"), 0600); err != nil {
							t.Fatal(err)
						}
						defer os.Remove(name)
					}
					return compile(ctx, result)
				}
				ctx := context.Background()
				for range 6 {
					w.poll(ctx)
				}
				if len(results) == 0 || results[len(results)-1].err != nil || w.generation == 1 && (name != "brief_test.go" || bad) {
					t.Fatalf("S6.2 accepted an unrelated revision or missed a retry: %+v after %d attempts", results, w.generation)
				}
				if (bad || name != "brief_test.go") && (len(results) != 1 || results[0].generation == 1) {
					t.Fatal("published a result for mismatched source inputs")
				}
			})
		}
	}
}

func TestVanishingOutputDirectories(t *testing.T) {
	root := t.TempDir()
	output := filepath.Join(root, "dist")
	if err := os.Mkdir(output, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(output, "theme.in"), []byte("package example"), 0600); err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" {
		if err := os.Symlink("dist/theme.in", filepath.Join(root, "theme.go")); err != nil {
			t.Fatal(err)
		}
	}
	rev, err := revision(root)
	if err != nil {
		t.Fatal(err)
	}
	var dirs []string
	for i := range 50 {
		dir := filepath.Join(output, fmt.Sprint(i))
		if err := os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
		dirs = append(dirs, dir)
	}
	stop, done := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(done)
		for {
			select {
			case <-stop:
				return
			default:
			}
			for _, dir := range dirs {
				if err := os.Remove(dir); err != nil {
					t.Error(err)
					return
				}
				if err := os.Mkdir(dir, 0700); err != nil {
					t.Error(err)
					return
				}
			}
		}
	}()
	defer func() { close(stop); <-done }()
	for range 25 {
		next, err := revision(root)
		if err != nil || next != rev {
			t.Fatalf("S6.3 empty directory activity changed scan: %v", err)
		}
	}
}

func TestSnapshotInputOverrides(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("requires macOS developer command")
	}
	t.Chdir(t.TempDir())
	root, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("GOWORK", "off")
	t.Setenv("GOPROXY", "off")
	if err := os.MkdirAll("cmd/tui-preview", 0700); err != nil {
		t.Fatal(err)
	}
	write := func(name, data string) {
		t.Helper()
		if err := os.WriteFile(name, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	const module = "module preview.test\ngo 1.25.0\n"
	write("go.mod", module)
	write("cmd/tui-preview/main.go", "//go:build design\n\npackage main\nfunc main(){}\n")
	write("dev.mod", module)
	write("overlay.json", "{}")
	ctx := context.Background()
	w := sourceWatcher(filepath.Join(t.TempDir(), "worker"))
	t.Setenv("GOFLAGS", "-tags=design -modfile=dev.mod -overlay=overlay.json")
	if _, err := w.initial(ctx); err != nil {
		t.Errorf("S6.1 relative overrides redirected the private build: %v", err)
	}
	for _, flag := range []string{"-modfile=" + filepath.Join(root, "dev.mod"), "-overlay=" + filepath.Join(root, "overlay.json")} {
		t.Setenv("GOFLAGS", "-tags=design "+flag)
		write("dev.mod", "invalid\n")
		write("overlay.json", "invalid\n")
		if _, err := w.initial(ctx); err != nil {
			t.Errorf("S6.1 private build read a live input with %s: %v", flag, err)
		}
	}
	write("dev.mod", module)
	t.Setenv("GOFLAGS", "-tags=design -modfile="+filepath.Join(root, "dev.mod"))
	var updates []buildResult
	w.emit = func(r buildResult) { updates = append(updates, r) }
	for _, data := range []string{"invalid\n", module} {
		write("go.mod", data)
		for range 3 {
			w.poll(ctx)
		}
	}
	if len(updates) != 2 || updates[0].err == nil || !strings.Contains(updates[0].err.Error(), "go.mod") || updates[1].err != nil {
		t.Fatalf("S6.2 lost the captured module error or correction: %+v", updates)
	}
}

func TestSnapshotAbsoluteWorkspace(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("requires macOS developer command")
	}
	t.Chdir(t.TempDir())
	root, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("GOPROXY", "off")
	t.Setenv("GOFLAGS", "")
	t.Setenv("GOWORK", filepath.Join(root, "go.work"))
	if err := os.MkdirAll("cmd/tui-preview", 0700); err != nil {
		t.Fatal(err)
	}
	work := fmt.Sprintf("go 1.25.0\nuse (\n %q\n)\n", root)
	for name, data := range map[string]string{
		"go.mod":                  "module preview.test\ngo 1.25.0\n",
		"go.work":                 work,
		"cmd/tui-preview/main.go": "package main\nfunc main(){}\n",
	} {
		if err := os.WriteFile(name, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	w := sourceWatcher(filepath.Join(t.TempDir(), "worker"))
	ctx := context.Background()
	if _, err := w.initial(ctx); err != nil {
		t.Fatalf("S6.1 workspace: %v", err)
	}
	if b, err := os.ReadFile("go.work"); err != nil || string(b) != work {
		t.Fatal("changed the original workspace")
	}
	relative := fmt.Sprintf("go 1.25.0\nuse %q\n", "../"+filepath.Base(root))
	if err := os.WriteFile("go.work", []byte(relative), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := w.initial(ctx); err != nil {
		t.Fatalf("S6.1 relative checkout reference: %v", err)
	}
	var updates []buildResult
	w.emit = func(r buildResult) { updates = append(updates, r) }
	for _, paths := range [][2]string{{".", root}, {root, "."}, {".", "./."}, {"../" + filepath.Base(root), "."}, {root, root}} {
		duplicate := fmt.Sprintf("go 1.25.0\nuse %q\nuse %q\n", paths[0], paths[1])
		if err := os.WriteFile("go.work", []byte(duplicate), 0600); err != nil {
			t.Fatal(err)
		}
		updates = nil
		for range 3 {
			w.poll(ctx)
		}
		if len(updates) != 1 || updates[0].err == nil || !strings.Contains(updates[0].err.Error(), "go.work") {
			t.Errorf("S6.1 duplicated %q should fail: %+v", paths, updates)
		}
		if b, err := os.ReadFile("go.work"); err != nil || string(b) != duplicate {
			t.Fatal("rewrote developer workspace")
		}
	}
	if err := os.WriteFile("go.work", []byte(work), 0600); err != nil {
		t.Fatal(err)
	}
	for range 3 {
		w.poll(ctx)
	}
	if len(updates) != 2 || updates[1].err != nil {
		t.Fatalf("S6.2 recovery after duplicate: %+v", updates)
	}
	updates = nil
	missing := "go 1.25.0\nuse ../src\n"
	if err := os.WriteFile("go.work", []byte(missing), 0600); err != nil {
		t.Fatal(err)
	}
	for range 3 {
		w.poll(ctx)
	}
	if len(updates) != 1 || updates[0].err == nil || !strings.Contains(updates[0].err.Error(), "../src") {
		t.Errorf("S6.1 private directory satisfied a missing workspace: %+v", updates)
	}
	if err := os.WriteFile("go.work", []byte(work), 0600); err != nil {
		t.Fatal(err)
	}
	for range 3 {
		w.poll(ctx)
	}
	if len(updates) != 2 || updates[1].err != nil {
		t.Fatalf("S6.2 missing path correction: %+v", updates)
	}
	if err := os.WriteFile("go.work", []byte("invalid statement\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := w.initial(ctx); err == nil || !strings.Contains(err.Error(), "go.work") {
		t.Fatalf("missing workspace error: %v", err)
	}
	t.Setenv("GOWORK", "off")
	if _, err := w.initial(ctx); err != nil {
		t.Fatal(err)
	}
}

func TestSnapshotBuildPath(t *testing.T) {
	w := snapshotCompiler(t, `
test "$GOWORK" -ef go.work
test -e go.work
test ! -e leftover.go
touch leftover.go
`)
	root, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("GOWORK", filepath.Join(root, "go.work"))
	if err := os.WriteFile("go.work", []byte("go 1.25\nuse .\n"), 0600); err != nil {
		t.Fatal(err)
	}
	var previous string
	for range 2 {
		if _, err := w.initial(context.Background()); err != nil {
			t.Fatal(err)
		}
		checkSnapshotCleanup(t)
		p, err := os.ReadFile(os.Getenv("CAPTURE"))
		if err != nil {
			t.Fatal(err)
		}
		if previous != "" && previous != string(p) {
			t.Fatalf("S6.4 changed compiler source path across warm builds: %q and %q", previous, p)
		}
		previous = string(p)
	}
}

func TestTransientInputs(t *testing.T) {
	for _, phase := range []string{"initial", "reload"} {
		for _, name := range []string{"internal/tui/brief.go", "internal/tui/testdata/palettes/brief.txt", "internal/first/only.go", "go.work"} {
			for _, bad := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/%s/error=%t", phase, name, bad), func(t *testing.T) {
					t.Setenv("BRIEF", name)
					script := `
mkdir -p "$CHECKOUT/internal/first"
echo temporary > "$CHECKOUT/$BRIEF"
observed=no
if test -e "$BRIEF"; then observed=yes; fi
rm "$CHECKOUT/$BRIEF"
`
					if bad {
						script += `if test "$observed" = no; then echo "missing dependency" >&2; exit 1; fi`
					} else {
						script += `if test "$observed" = yes; then echo "transient error" >&2; exit 1; fi`
					}
					w := snapshotCompiler(t, script)
					var got []error
					ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
					defer cancel()
					if phase == "initial" {
						_, err := w.initial(ctx)
						got = append(got, err)
					} else {
						w.emit = func(r buildResult) { got = append(got, r.err) }
						for range 5 {
							w.poll(ctx)
						}
						if err := os.WriteFile("editor.tmp", []byte("ignored"), 0600); err != nil {
							t.Fatal(err)
						}
						for range 3 {
							w.poll(ctx)
						}
					}
					if w.generation != 1 || len(got) != 1 || (got[0] != nil) != bad || bad && !strings.Contains(got[0].Error(), "missing dependency") {
						t.Fatalf("S6.2 expected stable outcome after one compile, got %v in %d attempts", got, w.generation)
					}
					checkSnapshotCleanup(t)
				})
			}
		}
	}
}

func TestBuildDirectoryActivity(t *testing.T) {
	for _, kind := range []string{"output", "linked", "missing", "chain", "root"} {
		for _, launch := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s/launch=%t", kind, launch), func(t *testing.T) {
				t.Setenv("KIND", kind)
				w := snapshotCompiler(t, `
for path in editor.tmp dist/log.tmp .generated/new.tmp internal/tui/draft.tmp; do
 : > "$CHECKOUT/$path"
 rm "$CHECKOUT/$path"
done
if test "$KIND" != output; then
 file="$CHECKOUT/.generated/theme.in"
 if test "$KIND" = root; then file="$CHECKOUT/theme.in"; fi
 if test -e "$file"; then mv "$file" "$file.saved"; fi
 echo changed > "$file"
 value=$(cat internal/tui/theme.go 2>/dev/null || true)
 rm "$file"
 if test -f "$file.saved"; then mv "$file.saved" "$file"; fi
 if test "$KIND" = chain || test "$KIND" = missing; then
  test -z "$value"
 else
  test "$value" = original
 fi
fi
`)
				for _, dir := range []string{"dist", ".generated", "testdata"} {
					if err := os.Mkdir(dir, 0700); err != nil {
						t.Fatal(err)
					}
				}
				target := ".generated/theme.in"
				if kind == "root" {
					target = "theme.in"
				}
				if kind == "root" || kind == "linked" {
					if err := os.WriteFile(target, []byte("original"), 0600); err != nil {
						t.Fatal(err)
					}
				}
				if kind == "chain" {
					if err := os.Symlink("../"+target, "testdata/alias"); err != nil {
						t.Fatal(err)
					}
					target = "testdata/alias"
				}
				if kind != "output" {
					if err := os.Symlink("../../"+target, "internal/tui/theme.go"); err != nil {
						t.Fatal(err)
					}
				}
				ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
				defer cancel()
				var got []error
				if launch {
					_, err := w.initial(ctx)
					got = append(got, err)
				} else {
					w.emit = func(r buildResult) { got = append(got, r.err) }
					for range 5 {
						w.poll(ctx)
					}
				}
				if len(got) != 1 || got[0] != nil || w.generation != 1 {
					t.Fatalf("S6.3 linked source with unrelated output: got %v after %d attempts", got, w.generation)
				}
				checkSnapshotCleanup(t)
			})
		}
	}
}

func TestVerboseDiagnostics(t *testing.T) {
	for _, chunk := range []int{13, 65536} {
		message := "before.go:42: first failure\n" + strings.Repeat("verbose output\n", 4000) + "\x1b[31mafter.go:17: late failure\x1b[0m"
		var b buildLog
		for len(message) > 0 {
			size := min(len(message), chunk)
			n, err := b.Write([]byte(message[:size]))
			if n != size || err != nil {
				t.Fatal(n, err)
			}
			message = message[size:]
		}
		detail := diagnostic(b.data.String())
		if len(detail) > 1024 || b.data.Len() > 8192 || strings.Contains(detail, "\x1b") || !strings.Contains(detail, "before.go:42") || !strings.Contains(detail, "after.go:17") {
			t.Errorf("chunk=%d lost a diagnostic or exceeded its bound, suffix %q", chunk, detail[max(0, len(detail)-65):])
		}
	}
}

func TestExplicitLocalImports(t *testing.T) {
	const module = "github.com/Zts0hg/vulpine"
	w := snapshotCompiler(t, `
test -e internal/tui/_palette/table.go
test -e internal/tui/.palette/value.go
test -e internal/tui/testdata/palette/color.go
test "$(cat internal/tui/.palette/tone.txt)" = green
test ! -e internal/tui/.palette/unrelated.txt
test ! -e internal/tui/.palette/unused/stale.go
test ! -e internal/tui/testdata/other.go
`)
	write := func(name, body string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(name), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(name, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("go.mod", "module "+module+"\n\ngo 1.25.0\n")
	dir := "internal/tui/"
	write(dir+"view.go", "package tui\nimport _ \""+module+"/internal/tui/_palette\"\n")
	write(dir+"_palette/table.go", "package palette\nimport _ \""+module+"/internal/tui/.palette\"\n")
	write(dir+".palette/value.go", "package palette\nimport _ \"embed\"\nimport _ \""+module+"/internal/tui/testdata/palette\"\n//go:embed tone.txt\nvar Tone string\n")
	write(dir+".palette/tone.txt", "green")
	write(dir+"testdata/palette/color.go", "package palette\n")
	write(dir+".palette/unrelated.txt", "ignored")
	write(dir+".palette/unused/stale.go", "ignored")
	write(dir+"testdata/other.go", "ignored")
	ctx := context.Background()
	var err error
	w.baseline, err = w.initial(ctx)
	if err != nil {
		t.Fatalf("missing explicit input: %v", err)
	}
	var results []buildResult
	w.emit = func(r buildResult) { results = append(results, r) }
	poll := func() {
		for range 3 {
			w.poll(ctx)
		}
	}
	write(dir+"testdata/other.go", "unrelated change")
	poll()
	if len(results) != 0 {
		t.Fatal("followed unrelated data")
	}
	if err := os.Remove(dir + "testdata/palette/color.go"); err != nil {
		t.Fatal(err)
	}
	poll()
	write(dir+"testdata/palette/color.go", "package palette\nconst Color=1\n")
	poll()
	if len(results) != 2 || results[0].err == nil || results[1].err != nil {
		t.Fatalf("explicit dependency failure and recovery: %+v", results)
	}
}

func TestChangedScanFailure(t *testing.T) {
	var got []string
	var failure error
	w := watcher{scan: func() (string, error) { return "ok", failure }, emit: func(r buildResult) { got = append(got, fmt.Sprint(r.err)) }, build: func(context.Context, *buildResult) error { return nil }}
	for _, f := range []error{errors.New("a.go"), errors.New("a.go"), errors.New("b.go"), nil, nil} {
		failure = f
		w.poll(context.Background())
	}
	if len(got) != 3 || !strings.Contains(got[0], "a.go") || !strings.Contains(got[1], "b.go") || got[2] != "<nil>" {
		t.Fatalf("wrong diagnostics: %q", got)
	}
}

func TestPackageDeclarationAtPublication(t *testing.T) {
	for _, initial := range []bool{true, false} {
		t.Run(fmt.Sprint(initial), func(t *testing.T) {
			w := snapshotCompiler(t, "")
			build := w.build
			w.build = func(ctx context.Context, r *buildResult) error {
				err := build(ctx, r)
				if r.generation == 1 {
					if e := os.WriteFile("internal/tui/brief_test.go", []byte("package conflict"), 0600); e != nil {
						t.Fatal(e)
					}
				}
				return err
			}
			ctx := context.Background()
			if initial {
				if _, err := w.initial(ctx); err != nil {
					t.Fatal(err)
				}
			} else {
				w.emit = func(r buildResult) {
					if r.generation == 1 || r.err != nil {
						t.Fatal("published obsolete result", r)
					}
				}
				for range 5 {
					w.poll(ctx)
				}
			}
			if w.generation != 2 {
				t.Fatal("did not retry changed package declarations")
			}
		})
	}
}
