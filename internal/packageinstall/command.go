package packageinstall

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/Zts0hg/foxharness/internal/processtree"
)

/* MaxCommandOutput independently bounds Git stdout and stderr. */
const MaxCommandOutput = 1 << 20

/* CommandCleanupTimeout bounds tree ownership and immediate-child reaping. */
const CommandCleanupTimeout = 5 * time.Second

/* ProcessError retains command and cleanup failures without leaking Git output. */
type ProcessError struct {
	/* Cause records execution, cancellation, timeout or output failure. */
	Cause error
	/* Cleanup records unresolved process ownership; staging must then be retained. */
	Cleanup error
}

/* Error reports a bounded operation failure without arguments or captured output. */
func (e *ProcessError) Error() string {
	return fmt.Sprintf("Git acquisition failed: %v", errors.Join(e.Cause, e.Cleanup))
}

/* Unwrap retains both cancellation and cleanup error identities. */
func (e *ProcessError) Unwrap() []error { return []error{e.Cause, e.Cleanup} }

/* CleanupIncomplete reports unresolved process ownership to resource owners. */
func (e *ProcessError) CleanupIncomplete() bool { return e.Cleanup != nil }

/* boundedOutput captures one stream and signals its first overflow. */
type boundedOutput struct {
	mu       sync.Mutex
	data     bytes.Buffer
	overflow chan struct{}
	once     sync.Once
}

/* Write stops retaining bytes at the stream's independent limit. */
func (b *boundedOutput) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	remaining := MaxCommandOutput - b.data.Len()
	if len(p) > remaining {
		b.data.Write(p[:remaining])
		b.once.Do(func() { close(b.overflow) })
		return remaining, fmt.Errorf("Git output exceeds %d bytes", MaxCommandOutput)
	}
	return b.data.Write(p)
}

/* bytes returns an independent captured result after process supervision. */
func (b *boundedOutput) bytes() []byte {
	b.mu.Lock()
	defer b.mu.Unlock()
	return bytes.Clone(b.data.Bytes())
}

/* runCommand owns TERM/KILL, Wait and bounded stream completion on every exit. */
func runCommand(ctx context.Context, dir, name string, args ...string) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	stdout := &boundedOutput{overflow: make(chan struct{})}
	stderr := &boundedOutput{overflow: make(chan struct{})}
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	cmd.Env = gitAcquisitionEnvironment(cmd.Environ())
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	// Allow pipe readers to finish under load after Git exits. A descendant
	// holding the pipe open still fails the operation and triggers tree cleanup.
	cmd.WaitDelay = time.Second
	tree, err := processtree.Start(cmd)
	if err != nil {
		return nil, &ProcessError{Cause: err}
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	var cause error
	waited := false
	select {
	case cause = <-done:
		waited = true
	case <-ctx.Done():
		cause = ctx.Err()
	case <-stdout.overflow:
		cause = fmt.Errorf("Git stdout exceeds %d bytes", MaxCommandOutput)
	case <-stderr.overflow:
		cause = fmt.Errorf("Git stderr exceeds %d bytes", MaxCommandOutput)
	}
	signalErr := tree.Signal(false)
	if !waited {
		timer := time.NewTimer(100 * time.Millisecond)
		select {
		case waitErr := <-done:
			waited = true
			cause = errors.Join(cause, waitErr)
		case <-timer.C:
		}
		timer.Stop()
	}
	cleanupErr := errors.Join(signalErr, tree.Close(CommandCleanupTimeout))
	if !waited {
		timer := time.NewTimer(CommandCleanupTimeout)
		select {
		case waitErr := <-done:
			cause = errors.Join(cause, waitErr)
		case <-timer.C:
			cleanupErr = errors.Join(cleanupErr, fmt.Errorf("Git process was not reaped within %s", CommandCleanupTimeout))
		}
		timer.Stop()
	}
	cause = errors.Join(cause, ctx.Err())
	select {
	case <-stdout.overflow:
		cause = errors.Join(cause, fmt.Errorf("Git stdout overflow"))
	default:
	}
	select {
	case <-stderr.overflow:
		cause = errors.Join(cause, fmt.Errorf("Git stderr overflow"))
	default:
	}
	if cause != nil || cleanupErr != nil {
		return nil, &ProcessError{Cause: cause, Cleanup: cleanupErr}
	}
	return stdout.bytes(), nil
}

/*
gitAcquisitionEnvironment clears the repository-local variables identified by
git rev-parse --local-env-vars, including inherited per-command configuration.
SSH and credential helpers, ordinary environment and global/user configuration
remain available when Git acquires into the independently owned staging repository.
*/
func gitAcquisitionEnvironment(environment []string) []string {
	result := make([]string, 0, len(environment))
	for _, entry := range environment {
		name, _, _ := strings.Cut(entry, "=")
		name = strings.ToUpper(name)
		switch name {
		case "GIT_ALTERNATE_OBJECT_DIRECTORIES", "GIT_CONFIG", "GIT_CONFIG_PARAMETERS", "GIT_CONFIG_COUNT",
			"GIT_OBJECT_DIRECTORY", "GIT_DIR", "GIT_WORK_TREE", "GIT_IMPLICIT_WORK_TREE", "GIT_GRAFT_FILE",
			"GIT_INDEX_FILE", "GIT_NO_REPLACE_OBJECTS", "GIT_REPLACE_REF_BASE", "GIT_PREFIX",
			"GIT_INTERNAL_SUPER_PREFIX", "GIT_SHALLOW_FILE", "GIT_COMMON_DIR":
			continue
		}
		if strings.HasPrefix(name, "GIT_CONFIG_KEY_") || strings.HasPrefix(name, "GIT_CONFIG_VALUE_") {
			continue
		}
		result = append(result, entry)
	}
	return result
}
