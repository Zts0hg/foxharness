package tuipreview

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"go/build"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/Zts0hg/vulpine/internal/processtree"
)

/* A compiler input can be a link to a differently named file within this checkout. */
func localSource(root, file string) (string, error) {
	target, err := filepath.EvalSymlinks(file)
	if err != nil {
		return "", err
	}
	rel, err := filepath.Rel(root, target)
	if err == nil && filepath.IsLocal(rel) {
		return filepath.ToSlash(rel), nil
	}
	/* An absolute link may use another spelling of this directory on APFS.
	Rebase only on an ancestor that is the very same directory. */
	for dir := filepath.Dir(target); ; dir = filepath.Dir(dir) {
		if sameEntry(root, dir) {
			rel, err := filepath.Rel(dir, target)
			if err == nil && filepath.IsLocal(rel) {
				return filepath.ToSlash(rel), nil
			}
		}
		if dir == filepath.Dir(dir) {
			return "", fs.ErrNotExist
		}
	}
}

/* Compare literal names using the volume's rules without following a leaf link. */
func sameEntry(a, b string) bool {
	left, err := os.Lstat(a)
	if err != nil {
		return false
	}
	right, err := os.Lstat(b)
	return err == nil && os.SameFile(left, right)
}

/*
revision walks the current module. Include file contents, names and timestamps so that
rename saves, same-sized edits and a second save during compilation invalidate the build.
*/
func revision(root string) (string, error) {
	id, err := scanInputs(root, false, nil)
	return id.source, err
}

type inputID struct{ source, tests string }

/*
A child directory may vanish after ReadDir. Its contents are absent
from this pass. Preserve failures at the root and all other I/O errors.
*/
func walkError(d fs.DirEntry, err error) error {
	if d != nil && d.IsDir() && errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}

func scanInputs(root string, tests bool, snapshot sourceSnapshot) (inputID, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return inputID{}, err
	}
	root, err = filepath.EvalSymlinks(abs)
	if err != nil {
		return inputID{}, err
	}
	sourceHash, testHash := sha256.New(), sha256.New()
	files := os.DirFS(root)
	confined, err := os.OpenRoot(root)
	if err != nil {
		return inputID{}, err
	}
	defer confined.Close()
	var packages []string
	var explicit explicitPackages
	buf := make([]byte, 32*1024)
	include := func(hash io.Writer, name, source string, d fs.DirEntry, linked bool) error {
		info, err := d.Info()
		if err != nil {
			return err
		}
		if snapshot == nil && !strings.HasSuffix(name, ".go") {
			f, err := confined.Open(filepath.FromSlash(source))
			if err != nil {
				return err
			}
			fmt.Fprintf(hash, "%q %d %d\n", name, info.Size(), info.ModTime().UnixNano())
			_, err = io.CopyBuffer(hash, struct{ io.Reader }{f}, buf)
			return errors.Join(err, f.Close())
		}
		body, err := confined.ReadFile(filepath.FromSlash(source))
		if err != nil {
			return err
		}
		fmt.Fprintf(hash, "%q %d %d\n", name, len(body), info.ModTime().UnixNano())
		hash.Write(body)
		snapshot.add(name, snapshotEntry{body: body, link: linked})
		if strings.HasSuffix(name, ".go") && !strings.HasSuffix(name, "_test.go") {
			explicit.discover(body)
			dir := path.Dir(name)
			if bytes.Contains(body, []byte("//go:embed")) && (len(packages) == 0 || packages[len(packages)-1] != dir) {
				packages = append(packages, dir)
			}
		}
		return nil
	}
	visit := func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return walkError(d, err)
		}
		if name == "." {
			return nil
		}
		base := d.Name()
		hidden := strings.HasPrefix(base, ".") || strings.HasPrefix(base, "_")
		if d.IsDir() {
			if hidden || base == "testdata" || base == "vendor" {
				return fs.SkipDir
			}
			/* Local packages may live under any top-level directory. */
			for _, marker := range []string{".git", "go.mod"} {
				if _, err := fs.Stat(files, path.Join(name, marker)); err == nil {
					return fs.SkipDir
				} else if !errors.Is(err, fs.ErrNotExist) {
					return err
				}
			}
			return nil
		}
		if hidden || (!buildInput(root, name) && !(tests && strings.HasSuffix(name, "_test.go"))) {
			return nil
		}
		/* Only test package checks use the secondary identity. A _test.go
		file selected by go:embed is also hashed below as an ordinary asset. */
		hash := sourceHash
		if strings.HasSuffix(name, "_test.go") {
			hash = testHash
		}
		source := name
		linked := d.Type()&fs.ModeSymlink != 0
		if linked {
			file := filepath.Join(root, name)
			link, err := os.Readlink(file)
			if err != nil {
				return err
			}
			fmt.Fprintf(hash, "symlink %q %q\n", name, link)
			source, err = localSource(root, file)
			if errors.Is(err, fs.ErrNotExist) {
				snapshot.add(name, snapshotEntry{link: true})
				return nil
			}
			if err != nil {
				return fmt.Errorf("%s: %w", name, err)
			}
			info, err := fs.Stat(files, source)
			if err != nil {
				return err
			}
			d = fs.FileInfoToDirEntry(info)
			fmt.Fprintf(hash, "resolved %q\n", source)
		}
		if !d.Type().IsRegular() {
			if linked {
				snapshot.add(name, snapshotEntry{link: true})
			}
			return nil
		}
		return include(hash, name, source, d, linked)
	}
	if err = fs.WalkDir(files, ".", visit); err != nil {
		return inputID{}, err
	}
	if err = explicit.visit(confined, visit); err != nil {
		return inputID{}, err
	}
	/* Go parses quoted paths and multiple patterns. Include conditional sources
	even when go build receives custom tags through the developer's GOFLAGS. */
	ctx := build.Default
	ctx.UseAllFiles = true
	/* Use the same boundary when go/build reads package files for embed directives. */
	ctx.OpenFile = func(file string) (io.ReadCloser, error) {
		source, err := localSource(root, file)
		if err != nil {
			return nil, err
		}
		info, err := fs.Stat(files, source)
		if err != nil {
			return nil, err
		}
		if !info.Mode().IsRegular() {
			return nil, fs.ErrNotExist
		}
		return confined.Open(filepath.FromSlash(source))
	}
	for _, dir := range packages {
		/* Send broken packages to the compiler so the diagnostic remains useful. */
		pkg, _ := ctx.ImportDir(filepath.Join(root, dir), 0)
		if pkg == nil || len(pkg.EmbedPatterns) == 0 {
			continue
		}
		err = fs.WalkDir(files, dir, func(name string, d fs.DirEntry, err error) error {
			if err != nil || name == dir {
				return walkError(d, err)
			}
			if d.Name() == ".git" || d.Name() == ".hg" || d.Name() == ".svn" || d.Name() == ".bzr" {
				if d.IsDir() {
					return fs.SkipDir
				}
				return nil
			}
			relative := strings.TrimPrefix(name, dir+"/")
			for _, pattern := range pkg.EmbedPatterns {
				if !embedMatch(filepath.Join(root, dir), pattern, relative, d.IsDir() || d.Type()&fs.ModeSymlink != 0) {
					continue
				}
				if d.Type().IsRegular() {
					return include(sourceHash, name, name, d, false)
				}
				/* Direct matches can fail even with no readable bytes. A go.mod
				along an asset path also moves it outside the package's module. */
				fmt.Fprintf(sourceHash, "embed %q %d\n", name, d.Type())
				snapshot.add(name, snapshotEntry{dir: d.IsDir(), link: !d.IsDir()})
				if d.IsDir() {
					if _, err := fs.Stat(files, path.Join(name, "go.mod")); err == nil {
						fmt.Fprintf(sourceHash, "module %q\n", name)
						snapshot.add(path.Join(name, "go.mod"), snapshotEntry{})
						return fs.SkipDir
					} else if !errors.Is(err, fs.ErrNotExist) {
						return err
					}
				}
				return nil
			}
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		})
		if err != nil {
			return inputID{}, err
		}
	}
	return inputID{source: fmt.Sprintf("%x", sourceHash.Sum(nil)), tests: fmt.Sprintf("%x", testHash.Sum(nil))}, nil
}

/* A matched directory contributes its tree. Only all: includes implicit hidden children. */
func embedMatch(base, pattern, name string, dir bool) bool {
	pattern, all := strings.CutPrefix(pattern, "all:")
	for _, part := range strings.Split(name, "/") {
		if pattern == "" {
			if !all && (strings.HasPrefix(part, ".") || strings.HasPrefix(part, "_")) {
				return false
			}
			continue
		}
		var segment string
		segment, pattern, _ = strings.Cut(pattern, "/")
		if ok, _ := path.Match(segment, part); !ok {
			/* Literal lookups follow the filesystem. Wildcards match actual names. */
			if strings.ContainsAny(segment, "*?[\\") || !fs.ValidPath(segment) || segment == "." ||
				!sameEntry(filepath.Join(base, segment), filepath.Join(base, part)) {
				return false
			}
		}
		base = filepath.Join(base, part)
	}
	return dir || pattern == ""
}

func buildInput(root, name string) bool {
	if path.Dir(name) == "." {
		for _, file := range []string{"go.mod", "go.sum", "go.work", "go.work.sum"} {
			if name == file || (strings.EqualFold(name, file) && sameEntry(filepath.Join(root, file), filepath.Join(root, name))) {
				return true
			}
		}
	}
	if strings.HasSuffix(name, "_test.go") || strings.HasSuffix(name, "~") {
		return false
	}
	switch path.Ext(name) {
	case ".go", ".s", ".S", ".sx", ".c", ".cc", ".cpp", ".cxx", ".C", ".h", ".hh", ".hpp", ".hxx", ".m", ".f", ".F", ".for", ".f90", ".swig", ".swigcxx", ".syso":
		return true
	}
	return false
}

type buildResult struct {
	inputs     string
	superseded bool
	revision   string
	generation int
	err        error
}

/*
watcher serializes compilation. A second identical poll provides a quiet interval.
A fresh check after compilation and another by the owner guard the two handoffs.
*/
type watcher struct {
	scan              func() (string, error)
	retryScan         func() (inputID, error)
	failedInputs      string
	build             func(context.Context, *buildResult) error
	emit              func(buildResult)
	baseline, pending string
	generation        int
	scanFailure       string
}

func sourceWatcher(output string) watcher {
	return watcher{
		scan:      func() (string, error) { return revision(".") },
		retryScan: func() (inputID, error) { return scanInputs(".", true, nil) },
		build:     func(ctx context.Context, r *buildResult) error { return buildSnapshot(ctx, output, r) },
	}
}

func (w *watcher) compile(ctx context.Context, rev string) buildResult {
	w.generation++
	buildCtx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	r := buildResult{revision: rev, generation: w.generation}
	r.err = w.build(buildCtx, &r)
	r.superseded = errors.Is(r.err, errSuperseded)
	return r
}

/* go run supplies no source identity. Bracket the first owned build just like a reload. */
func (w *watcher) initial(ctx context.Context) (string, error) {
	rev, err := w.scan()
	for err == nil && ctx.Err() == nil {
		result := w.compile(ctx, rev)
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		next, scanErr := w.scan()
		if scanErr != nil {
			return "", scanErr
		}
		if !result.superseded && next == rev && w.current(result) {
			return rev, result.err
		}
		rev = next
	}
	return "", errors.Join(ctx.Err(), err)
}

func (w *watcher) run(ctx context.Context) {
	ticker := time.NewTicker(350 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			w.poll(ctx)
		}
	}
}

func (w *watcher) current(r buildResult) bool {
	/* Test declarations participate in Go package loading for a requested
	build even though changing tests alone does not refresh a healthy view. */
	if r.inputs != "" && w.retryScan != nil {
		id, err := w.retryScan()
		return r.inputs == retryKey(id, err) && (err != nil || id.source == r.revision)
	}
	now, err := w.scan()
	return err == nil && now == r.revision
}

/* A failed scan has a retry key too. Restoring readability must trigger a build. */
func retryKey(id inputID, err error) string {
	if err != nil {
		return "scan error: " + err.Error()
	}
	return id.source + ":" + id.tests
}

func (w *watcher) retryIdentity() string {
	if w.retryScan == nil {
		return ""
	}
	return retryKey(w.retryScan())
}

func (w *watcher) poll(ctx context.Context) {
	rev, err := w.scan()
	/* Go checks test package declarations during package loading. Only a
	failed build needs retries on test-only saves, such as a package rename. */
	if err == nil && rev == w.baseline && w.failedInputs != "" {
		if w.retryIdentity() != w.failedInputs {
			w.baseline, w.pending, w.failedInputs = "", "", ""
		}
	}
	if err != nil {
		if w.scanFailure != err.Error() {
			w.emit(buildResult{err: fmt.Errorf("scan source: %w", err)})
		}
		w.scanFailure = err.Error()
		w.baseline, w.pending = "", ""
		return
	}
	w.scanFailure = ""
	if rev == w.baseline || rev != w.pending {
		w.pending = rev
		return
	}
	r := w.compile(ctx, rev)
	if ctx.Err() != nil || r.superseded || !w.current(r) {
		w.pending = ""
		return
	}
	w.baseline, w.failedInputs = rev, ""
	if r.err != nil {
		w.failedInputs = r.inputs
	}
	w.emit(r)
}

/* Keep Buffer private. Promoting ReadFrom would let io.Copy bypass Write's limit. */
type buildLog struct{ data bytes.Buffer }

func (b *buildLog) Write(p []byte) (int, error) {
	/* Retain both an early compiler error and a trailing diagnostic after
	verbose tool output. Tell the writer that the entire chunk was drained. */
	const limit = 8192
	n := len(p)
	used, _ := b.data.Write(p[:min(n, limit-b.data.Len())])
	if rest := p[used:]; len(rest) > 0 {
		data := b.data.Bytes()
		copy(data[limit/2-5:], " ... ")
		tail := data[limit/2:]
		if len(rest) >= len(tail) {
			copy(tail, rest[len(rest)-len(tail):])
		} else {
			copy(tail, tail[len(rest):])
			copy(tail[len(tail)-len(rest):], rest)
		}
	}
	return n, nil
}

/*
runBuild groups the compiler and its descendants separately from the interactive process.
Drain the bounded log until Wait returns, including after cancellation.
*/
func runBuild(ctx context.Context, cmd *exec.Cmd, dir string) (err error) {
	if err := ctx.Err(); err != nil {
		return err
	}
	/* Forced process-tree shutdown can bypass the compiler's own cleanup. */
	base, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	scratch, err := os.MkdirTemp(base, "compile-")
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(scratch)) }()
	cmd.Env = append(cmd.Environ(), "GOTMPDIR="+scratch, "TMPDIR="+scratch)
	var output buildLog
	if cmd.Stdout == nil {
		cmd.Stdout = &output
	}
	cmd.Stderr = &output
	cmd.WaitDelay = 2 * time.Second
	tree, err := processtree.Start(cmd)
	if err != nil {
		return err
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err = <-done:
		cleanup := tree.Close(2 * time.Second)
		if err != nil {
			return errors.Join(fmt.Errorf("%w: %s", err, strings.TrimSpace(output.data.String())), cleanup)
		}
		return cleanup
	case <-ctx.Done():
		cleanup := tree.Close(2 * time.Second)
		<-done
		return errors.Join(ctx.Err(), cleanup)
	}
}
