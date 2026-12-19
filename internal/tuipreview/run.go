package tuipreview

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"

	"github.com/Zts0hg/vulpine/internal/tui"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"golang.org/x/term"
)

const workerArg = "--terminal-worker"

/* resume contains no user inputs, background operations or live model data. */
type resume struct {
	Selection selection
	Revision  string
	Blurred   bool
	Failure   string `json:",omitempty"`
	inputs    string
}

type buildNotice struct {
	Revision, Failure string
}

type launch struct {
	resume
	Output string
}

/* Run checks the developer entry and owns one private sequence of terminal processes. */
func Run(args []string) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	defer stop()
	if runtime.GOOS == "darwin" && len(args) == 1 && args[0] == workerArg {
		return terminalWorker(ctx)
	}
	if len(args) != 0 {
		return fmt.Errorf("usage: go run ./cmd/tui-preview")
	}
	if err := prerequisites(".", runtime.GOOS, term.IsTerminal(int(os.Stdin.Fd())) && term.IsTerminal(int(os.Stdout.Fd()))); err != nil {
		return err
	}
	return withInstance("", func(dir string) error {
		first := filepath.Join(dir, "initial")
		w := sourceWatcher(first)
		rev, err := w.initial(ctx)
		if ctx.Err() != nil {
			return nil
		}
		if err != nil {
			/* go run compiled a usable fallback before the current scan. Leave its
			revision unknown so the supervisor retries while the worker displays it. */
			fallback, lookupErr := os.Executable()
			if lookupErr != nil {
				return errors.Join(err, lookupErr)
			}
			return supervise(ctx, dir, fallback, fallbackState(err))
		}
		return supervise(ctx, dir, first, resume{Revision: rev})
	})
}

func prerequisites(root, platform string, terminal bool) error {
	if platform != "darwin" {
		return errors.New("the developer preview requires macOS")
	}
	if !terminal {
		return errors.New("start from an interactive terminal")
	}
	mod, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil || !strings.Contains(string(mod), "module "+modulePath) {
		return errors.New("run go run ./cmd/tui-preview at the Vulpine source root")
	}
	for _, name := range []string{"cmd/tui-preview/main.go", "internal/tui/model.go"} {
		if info, err := os.Stat(filepath.Join(root, name)); err != nil || !info.Mode().IsRegular() {
			return fmt.Errorf("missing source %s", name)
		}
	}
	_, err = exec.LookPath("go")
	return err
}

func withInstance(base string, run func(string) error) (err error) {
	dir, err := os.MkdirTemp(base, "vulpine-tui-preview-")
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(dir)) }()
	return run(dir)
}

/*
adoption checks for a save while the old terminal released its screen.
Rerunning the previous executable with its own revision keeps a later edit pending.
*/
func adoption(previous, next resume, current string) (resume, bool) {
	if current == next.Revision {
		return next, true
	}
	next.Revision = previous.Revision
	next.Failure = previous.Failure
	return next, false
}

func fallbackState(err error) resume {
	return resume{Failure: diagnostic(err.Error())}
}

/*
	The supervisor retains the full input identity locally. Check it

after the old worker releases the terminal, before launching the new one.
*/
func checkedAdoption(previous, next resume) (resume, bool) {
	id, err := scanInputs(".", true, nil)
	if err != nil || next.inputs != retryKey(id, err) {
		return adoption(previous, next, "")
	}
	return adoption(previous, next, id.source)
}

func supervise(ctx context.Context, dir, exe string, state resume) error {
	outputs := [2]string{filepath.Join(dir, "first"), filepath.Join(dir, "second")}
	for ctx.Err() == nil {
		next, err := runChild(ctx, exe, launch{state, outputs[0]})
		if ctx.Err() != nil {
			return nil
		}
		if err != nil {
			return fmt.Errorf("terminal worker: %w", err)
		}
		if next.Revision == "" {
			return nil
		}
		var adopt bool
		state, adopt = checkedAdoption(state, next)
		if adopt {
			exe = outputs[0]
			outputs[0], outputs[1] = outputs[1], outputs[0]
		}
	}
	return nil
}

/*
runChild keeps the interactive process in the foreground group. Two inherited
pipes carry bounded JSON records. The owner keeps the compiler handle even if
the worker dies and restores the terminal on abnormal exit.
*/
func runChild(ctx context.Context, exe string, start launch) (resume, error) {
	var result resume
	input, send, err := os.Pipe()
	if err != nil {
		return result, err
	}
	defer input.Close()
	defer send.Close()
	receive, output, err := os.Pipe()
	if err != nil {
		return result, err
	}
	defer receive.Close()
	defer output.Close()
	cmd := exec.CommandContext(ctx, exe, workerArg)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	cmd.ExtraFiles = []*os.File{input, output}
	cmd.Cancel = func() error { return cmd.Process.Signal(os.Interrupt) }
	cmd.WaitDelay = 8 * time.Second
	fd := int(os.Stdin.Fd())
	saved, _ := term.GetState(fd)
	if err := cmd.Start(); err != nil {
		return result, err
	}
	input.Close()
	output.Close()
	wait := func() error {
		err := cmd.Wait()
		if err != nil && saved != nil && term.IsTerminal(int(os.Stdout.Fd())) {
			/* Bubble Tea normally does this itself. A crashed worker cannot. */
			_, resetErr := io.WriteString(os.Stdout, ansi.ResetBracketedPasteMode+ansi.ResetButtonEventMouseMode+
				ansi.ResetAnyEventMouseMode+ansi.ResetSgrExtMouseMode+ansi.ResetFocusEventMode+
				ansi.ResetAltScreenSaveCursorMode+ansi.ShowCursor)
			err = errors.Join(err, resetErr, term.Restore(fd, saved))
		}
		return err
	}
	stream := json.NewEncoder(send)
	if err := stream.Encode(start.resume); err != nil {
		send.Close()
		return result, errors.Join(err, wait())
	}
	watchCtx, stop := context.WithCancel(ctx)
	defer stop()
	w := sourceWatcher(start.Output)
	w.baseline = start.Revision
	var candidateInputs string
	w.emit = func(r buildResult) {
		msg := buildNotice{Revision: r.revision}
		if r.err != nil {
			msg.Failure = diagnostic(r.err.Error())
		} else {
			candidateInputs = r.inputs
		}
		if err := stream.Encode(msg); err != nil || r.err == nil {
			/* No further builds may overwrite the candidate during handoff. */
			stop()
		}
	}
	stopped := make(chan struct{})
	go func() { defer close(stopped); w.run(watchCtx) }()
	err = json.NewDecoder(io.LimitReader(receive, 4096)).Decode(&result)
	if errors.Is(err, io.EOF) {
		err = nil
	}
	childErr := wait()
	stop()
	<-stopped
	result.inputs = candidateInputs
	return result, errors.Join(err, childErr)
}

func (state resume) controller() *controller {
	c := newController(state.Selection)
	c.opts.Blurred = state.Blurred
	c.stale = state.Failure
	return c
}

func (c *controller) handoff() resume {
	if c.exiting {
		return resume{}
	}
	return resume{Selection: c.sel, Revision: c.replacement, Blurred: c.opts.Blurred}
}

func showTerminal(parent context.Context, start resume, updates *bufio.Scanner) (resume, error) {
	ctx, cancel := context.WithCancel(parent)
	defer cancel()
	tui.PreparePreviewTerminal()
	c := start.controller()
	p := tea.NewProgram(c, tea.WithAltScreen(), tea.WithMouseCellMotion(), tea.WithReportFocus(), tea.WithContext(ctx), tea.WithoutSignalHandler())
	go func() {
		defer cancel()
		for updates.Scan() {
			var update buildNotice
			if json.Unmarshal(updates.Bytes(), &update) != nil {
				return
			}
			if update.Failure != "" {
				p.Send(buildFailure(update.Failure))
			} else if update.Revision != "" {
				p.Send(replace{update.Revision})
			}
		}
	}()
	_, err := p.Run()
	if parent.Err() != nil {
		return resume{}, nil
	}
	return c.handoff(), err
}
