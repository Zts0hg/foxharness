package slash

import (
	"context"
	"errors"
	"fmt"
	"github.com/Zts0hg/foxharness/internal/privatefile"
	"io"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"time"

	"github.com/Zts0hg/foxharness/internal/processtree"
)

// DefaultShellTimeout is the default upper bound on shell embedding
// execution. Callers may override per-call via ExecuteEmbeddedShell.
const DefaultShellTimeout = 30 * time.Second

const maxEmbeddedShellOutputBytes = 1 << 20

// shellEmbedRe matches the !`command` syntax. The non-greedy capture
// stops at the first backtick so multiple embeddings on one line are
// parsed independently.
var shellEmbedRe = regexp.MustCompile("!`([^`]+)`")

// EmbeddedShellCommands returns shell embeddings in execution order without
// running them.
func EmbeddedShellCommands(content string) []string {
	matches := shellEmbedRe.FindAllStringSubmatch(content, -1)
	commands := make([]string, 0, len(matches))
	for _, match := range matches {
		if len(match) > 1 {
			commands = append(commands, match[1])
		}
	}
	return commands
}

// ExecuteEmbeddedShell replaces every !`command` occurrence in content
// with the trimmed stdout produced by running the command via `sh -c`.
// Failures (non-zero exit, timeout, missing binary, cancellation of
// parent ctx) are reported inline as `[ERROR: ...]` markers so the
// command body remains a valid prompt.
//
// parent provides cancellation: if the caller's context is canceled
// (e.g. the user pressed Ctrl+C while the TUI prepare stage was
// running), in-flight embeddings are killed via the child process
// context derived from parent. timeout caps each individual embedded
// command; 0 selects DefaultShellTimeout. workDir, when non-empty,
// scopes the shell's current working directory.
func ExecuteEmbeddedShell(parent context.Context, content, workDir string, timeout time.Duration) (string, error) {
	if parent == nil {
		parent = context.Background()
	}
	if !strings.Contains(content, "!`") {
		return content, nil
	}
	if timeout <= 0 {
		timeout = DefaultShellTimeout
	}
	out := shellEmbedRe.ReplaceAllStringFunc(content, func(match string) string {
		sub := shellEmbedRe.FindStringSubmatch(match)
		if len(sub) < 2 {
			return match
		}
		stdout, runErr := runShellOnce(parent, sub[1], workDir, timeout)
		if runErr != nil {
			return formatShellError(sub[1], runErr)
		}
		return strings.TrimRight(stdout, "\n")
	})
	return out, nil
}

func runShellOnce(parent context.Context, command, workDir string, timeout time.Duration) (string, error) {
	ctx, cancel := context.WithTimeout(parent, timeout)
	defer cancel()
	output := &boundedShellOutput{}
	err, cleanupErr := runEmbeddedShell(ctx, command, workDir, output)
	switch {
	case errors.Is(parent.Err(), context.Canceled):
		return "", errors.Join(errors.New("canceled"), cleanupErr)
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		return "", errors.Join(fmt.Errorf("timeout after %s", timeout), cleanupErr)
	case cleanupErr != nil:
		return "", errors.Join(err, cleanupErr)
	}
	if output.overflow {
		return "", fmt.Errorf("stdout exceeded %d bytes", maxEmbeddedShellOutputBytes)
	}
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return "", fmt.Errorf("exit code %d", exitErr.ExitCode())
		}
		return "", err
	}
	return privatefile.Output(string(output.data)), nil
}

/*
runEmbeddedShell keeps cancellation active until both the shell and its
stdout complete. A background job can inherit the pipe after sh exits,
when exec.CommandContext has already stopped watching the context.
*/
func runEmbeddedShell(ctx context.Context, command, workDir string, output io.Writer) (runErr, cleanupErr error) {
	if err := ctx.Err(); err != nil {
		return err, nil
	}
	reader, writer, err := os.Pipe()
	if err != nil {
		return err, nil
	}
	defer reader.Close()
	cmd := exec.CommandContext(ctx, "sh", "-c", command)
	/* Keep the startup context check, then supervise the whole tree. */
	cmd.Cancel = nil
	cmd.Dir = workDir
	cmd.Stdout = writer
	tree, err := processtree.Start(cmd)
	_ = writer.Close()
	if err != nil {
		return err, nil
	}

	const cleanupTimeout = time.Second
	done := make(chan error, 2)
	go func() { done <- cmd.Wait() }()
	go func() {
		_, err := io.Copy(output, reader)
		done <- err
	}()
	cancelled := ctx.Done()
	var cleanupDeadline <-chan time.Time
	for pending := 2; pending > 0; {
		select {
		case err := <-done:
			runErr = errors.Join(runErr, err)
			pending--
		case <-cancelled:
			cancelled = nil
			_ = reader.Close()
			cleanupErr = tree.Close(cleanupTimeout)
			cleanupDeadline = time.After(cleanupTimeout)
		case <-cleanupDeadline:
			return ctx.Err(), errors.Join(cleanupErr, errors.New("shell or stdout did not finish during cleanup"))
		}
	}
	if cleanupDeadline == nil {
		cleanupErr = tree.Release(cleanupTimeout)
	}
	return runErr, cleanupErr
}

type boundedShellOutput struct {
	data     []byte
	overflow bool
}

func (o *boundedShellOutput) Write(p []byte) (int, error) {
	remaining := maxEmbeddedShellOutputBytes - len(o.data)
	if remaining > 0 {
		keep := len(p)
		if keep > remaining {
			keep = remaining
		}
		o.data = append(o.data, p[:keep]...)
	}
	if len(p) > remaining {
		o.overflow = true
	}
	return len(p), nil
}

func formatShellError(command string, err error) string {
	return fmt.Sprintf("[ERROR: command failed: %s: %v]", strings.TrimSpace(command), err)
}
