package tuipreview

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

/*
The scan retains the bytes it hashed only when preparing a build. Entries
are keyed by their package path, including for links to another filename.
A nil body on a link means its target is unavailable to this checkout.
*/
type snapshotEntry struct {
	body      []byte
	dir, link bool
}

type sourceSnapshot map[string]snapshotEntry

func (s sourceSnapshot) add(name string, e snapshotEntry) {
	if s != nil {
		if _, present := s[name]; !present {
			s[name] = e
		}
	}
}

func (s sourceSnapshot) write(ctx context.Context, base string) (string, error) {
	root := filepath.Join(base, "src")
	if err := os.Mkdir(root, 0700); err != nil {
		return "", err
	}
	for name, e := range s {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		dest := filepath.Join(root, name)
		if e.dir {
			if err := os.MkdirAll(dest, 0700); err != nil {
				return "", err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(dest), 0700); err != nil {
			return "", err
		}
		if e.link {
			/* Keep link semantics for go:embed and dangling targets. Even
			an absolute source link must never lead back to live inputs. */
			target := filepath.Join(base, "targets", name)
			if err := os.MkdirAll(filepath.Dir(target), 0700); err != nil {
				return "", err
			}
			if err := os.Symlink(target, dest); err != nil {
				return "", err
			}
			if e.body == nil {
				continue
			}
			dest = target
		}
		if err := os.WriteFile(dest, e.body, 0600); err != nil {
			return "", err
		}
	}
	return root, nil
}

var errSuperseded = errors.New("source changed during build")

/*
Go reads a fixed copy even if a file appears and disappears between polls.
Compare that copy's identity against the checkout for both compiler outcomes.
The caller separately checks the revision requested by the terminal.
*/
func buildSnapshot(ctx context.Context, output string, result *buildResult) (err error) {
	snapshot := make(sourceSnapshot)
	captured, err := scanInputs(".", true, snapshot)
	result.inputs = retryKey(captured, err)
	if err != nil {
		if _, again := scanInputs(".", true, nil); again == nil {
			return errSuperseded
		}
		return fmt.Errorf("capture build inputs: %w", err)
	}
	/* Bind the outer revision and retry key to this same walk. An
	intermediate edit may survive capture and its entire recheck. */
	if captured.source != result.revision {
		return errSuperseded
	}
	output, err = filepath.Abs(output)
	if err != nil {
		return err
	}
	err = snapshot.compile(ctx, output)
	if ctx.Err() != nil {
		return ctx.Err()
	}
	current, scanErr := scanInputs(".", true, nil)
	if scanErr != nil || current != captured {
		return errSuperseded
	}
	if err != nil {
		return err
	}
	/* A non-main package builds an archive. Keep Darwin's default PIE
	mode and reuse the compilation cache populated by go run. */
	if _, err := exec.LookPath(output); err != nil {
		return fmt.Errorf("cmd/tui-preview must build an executable (package main): %w", err)
	}
	return nil
}

/*
One serial build per private instance. Reusing the absolute source
path helps Go reuse cached packages. Every build gets fresh contents.
*/
func (s sourceSnapshot) compile(ctx context.Context, output string) (err error) {
	base := filepath.Join(filepath.Dir(output), "snapshot")
	if err := os.Mkdir(base, 0700); err != nil {
		return err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(base)) }()
	root, err := s.write(ctx, base)
	if err != nil {
		return fmt.Errorf("write source snapshot: %w", err)
	}
	/* An inherited -modfile or -overlay can point back to the live checkout.
	Select the captured module and sources without discarding build tags. */
	cmd := exec.Command("go", "build", "-mod=readonly", "-modfile=", "-overlay=", "-buildvcs=false", "-o", output, "./cmd/tui-preview")
	cmd.Dir = root
	/* Never let Go discover a workspace above the private directory or
	reopen the live root through an inherited absolute GOWORK. */
	work := "off"
	if os.Getenv("GOWORK") != "off" {
		file := filepath.Join(root, "go.work")
		if _, statErr := os.Lstat(file); statErr == nil {
			if err := relocateWorkspace(ctx, root, file, base); err != nil {
				return err
			}
			work = file
		}
	}
	cmd.Env = append(cmd.Environ(), "GOWORK="+work)
	return runBuild(ctx, cmd, filepath.Dir(output))
}

/*
Use Go's workspace parser for quoted paths and grouped use directives.
Redirect paths that point back to the original checkout, including
absolute paths and relative paths such as ../project.
*/
func relocateWorkspace(ctx context.Context, root, file, base string) error {
	edit := func(args ...string) *exec.Cmd {
		cmd := exec.Command("go", append(append([]string{"work", "edit"}, args...), file)...)
		cmd.Dir = root
		cmd.Env = append(cmd.Environ(), "GOWORK=off", "GOTOOLCHAIN=local")
		return cmd
	}
	var data bytes.Buffer
	read := edit("-json")
	read.Stdout = &data
	if err := runBuild(ctx, read, base); err != nil {
		return fmt.Errorf("read go.work: %w", err)
	}
	var workspace struct{ Use []struct{ DiskPath string } }
	if err := json.Unmarshal(data.Bytes(), &workspace); err != nil {
		return fmt.Errorf("parse go.work: %w", err)
	}
	/* go work edit merges repeated use entries. Check all references
	before relocating one so an invalid saved workspace stays invalid. */
	var checkout string
	for _, u := range workspace.Use {
		dest, err := filepath.EvalSymlinks(u.DiskPath)
		if err != nil {
			return fmt.Errorf("go.work: cannot resolve use %q in the checkout: %w", u.DiskPath, err)
		}
		if !sameEntry(".", dest) {
			return fmt.Errorf("go.work: use %q does not name this checkout, preview requires a standalone module", u.DiskPath)
		}
		if checkout != "" {
			return fmt.Errorf("go.work: checkout appears multiple times in workspace (%q and %q)", checkout, u.DiskPath)
		}
		checkout = u.DiskPath
	}
	if checkout == "" || checkout == "." {
		return nil
	}
	return runBuild(ctx, edit("-dropuse="+checkout, "-use=."), base)
}
