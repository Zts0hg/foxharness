package extensionproc

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/Zts0hg/foxharness/agent"
	"github.com/Zts0hg/foxharness/extension"
	"github.com/Zts0hg/foxharness/internal/processtree"
)

const (
	/* StartupTimeout bounds initialization independently of core run deadlines. */
	StartupTimeout = 5 * time.Second
	/* CleanupTimeout bounds terminal process ownership cleanup. */
	CleanupTimeout = 5 * time.Second
	/* MaxStderrBytes bounds stderr independently from protocol frame bounds. */
	MaxStderrBytes = 1 << 20
)

/* Config supplies validated package resources and manifest-derived registration. */
type Config struct {
	/* Root is the leased generation authority; the caller retains ownership. */
	Root *os.Root
	/* Command is an exact executable/interpreter argument array without a shell. */
	Command []string
	/* Initialization binds identity, expected registrations and candidate mode. */
	Initialization extension.Initialization
}

/* Worker owns protocol, process tree and all terminal cleanup evidence. */
type Worker struct {
	client      *extension.Client
	tree        processtree.Tree
	cmd         *exec.Cmd
	packageName string
	probe       bool
	mu          sync.Mutex
	failure     error
	waitErr     error
	cleanupErr  error
	waitDone    chan struct{}
	closing     chan struct{}
	done        chan struct{}
	closeOnce   sync.Once
	stderr      *stderrCollector
	callbacks   extension.HostCallbacks
	invocations map[string]*invocationBinding
}

/*
Start launches and initializes one worker using a separate lifetime context.
The caller's context bounds startup only; successful workers remain owned until
Close. Failed startup always attempts fresh bounded process cleanup.
*/
func Start(ctx context.Context, config Config, callbacks extension.HostCallbacks) (*Worker, error) {
	startup, cancel := context.WithTimeout(ctx, StartupTimeout)
	defer cancel()
	if err := startup.Err(); err != nil {
		return nil, err
	}
	command, err := resolveCommand(config)
	if err != nil {
		return nil, err
	}
	cmd := exec.Command(command, config.Command[1:]...)
	cmd.Dir = config.Root.Name()
	cmd.WaitDelay = 100 * time.Millisecond
	input, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	output, err := cmd.StdoutPipe()
	if err != nil {
		input.Close()
		return nil, err
	}
	stderr := &stderrCollector{overflow: make(chan struct{})}
	cmd.Stderr = stderr
	tree, err := processtree.Start(cmd)
	if err != nil {
		input.Close()
		output.Close()
		return nil, err
	}
	if config.Initialization.Probe {
		callbacks = extension.HostCallbacks{}
	}
	w := &Worker{tree: tree, cmd: cmd, packageName: config.Initialization.Package, probe: config.Initialization.Probe, waitDone: make(chan struct{}), closing: make(chan struct{}), done: make(chan struct{}), stderr: stderr}
	w.callbacks = callbacks
	w.invocations = map[string]*invocationBinding{}
	w.client = extension.NewClient(context.Background(), output, input, extension.HostCallbacks{RunStage: w.runStage, Progress: w.progress})
	go func() { err := cmd.Wait(); w.mu.Lock(); w.waitErr = err; w.mu.Unlock(); close(w.waitDone) }()
	go w.monitor()
	initialization := config.Initialization
	initialization.PackageRoot = config.Root.Name()
	if _, err := w.client.Initialize(startup, initialization); err != nil {
		w.recordFailure(err)
		cleanupErr := w.Close()
		return nil, errors.Join(w.unavailable(err), cleanupErr)
	}
	if err := startup.Err(); err != nil {
		cleanupErr := w.Close()
		return nil, errors.Join(err, cleanupErr)
	}
	select {
	case <-w.closing:
		return nil, errors.Join(w.Err(), w.Close())
	default:
	}
	return w, nil
}

/* resolveCommand confines declared executable paths and resolves named interpreters. */
func resolveCommand(config Config) (string, error) {
	if config.Root == nil || len(config.Command) == 0 || strings.TrimSpace(config.Command[0]) == "" {
		return "", fmt.Errorf("worker root and command are required")
	}
	for _, arg := range config.Command {
		if strings.ContainsRune(arg, 0) {
			return "", fmt.Errorf("worker command contains NUL")
		}
	}
	actual, err := config.Root.Stat(".")
	if err != nil {
		return "", err
	}
	named, err := os.Stat(config.Root.Name())
	if err != nil || !os.SameFile(actual, named) {
		return "", fmt.Errorf("worker root path no longer identifies its opened generation")
	}
	name := config.Command[0]
	if strings.ContainsAny(name, "/\\") || filepath.IsAbs(name) {
		if !filepath.IsLocal(name) || strings.Contains(name, "\\") {
			return "", fmt.Errorf("worker executable must be confined to its generation")
		}
		info, err := config.Root.Stat(name)
		if err != nil {
			return "", err
		}
		if !info.Mode().IsRegular() {
			return "", fmt.Errorf("worker executable is not a regular file")
		}
		return filepath.Join(config.Root.Name(), name), nil
	}
	return exec.LookPath(name)
}

/* Invoke executes a workflow without replacing its bound host stage authority. */
func (w *Worker) Invoke(ctx context.Context, invocation extension.Invocation) (json.RawMessage, error) {
	if w.probe {
		return nil, w.unavailable(fmt.Errorf("candidate mode forbids execution"))
	}
	if err := w.available(); err != nil {
		return nil, err
	}
	binding, err := w.bindInvocation(ctx, invocation)
	if err != nil {
		return nil, err
	}
	defer w.releaseInvocation(binding)
	return w.client.Invoke(binding.ctx, invocation)
}

/* Execute runs an ordinary, child or scenario tool with its existing run context. */
func (w *Worker) Execute(ctx context.Context, execution extension.Execution) (agent.ToolResult, error) {
	if w.probe {
		return agent.ToolResult{}, w.unavailable(fmt.Errorf("candidate mode forbids execution"))
	}
	if err := w.available(); err != nil {
		return agent.ToolResult{}, err
	}
	return w.client.Execute(ctx, execution)
}

/* available rejects failed/closed startup instances without hidden restart. */
func (w *Worker) available() error {
	select {
	case <-w.closing:
		return w.unavailable(w.Err())
	default:
	}
	if err := w.client.Err(); err != nil {
		return w.unavailable(err)
	}
	return nil
}

/* unavailable attributes a transport/process failure to its owning package. */
func (w *Worker) unavailable(err error) error {
	message := fmt.Sprintf("package %q worker unavailable", w.packageName)
	if err != nil {
		message += ": " + err.Error()
	} else {
		message += ": instance is closed"
	}
	return &agent.Failure{Code: agent.CodeEntryUnavailable, Message: message, Phase: "worker", Cause: err}
}

/* recordFailure retains the first terminal cause independently from cleanup. */
func (w *Worker) recordFailure(err error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.failure == nil {
		w.failure = err
	}
}

/* Err returns attributable startup-instance failure and known cleanup evidence. */
func (w *Worker) Err() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	return errors.Join(w.failure, w.cleanupErr)
}

/* Done closes after the owned cleanup attempt finishes. */
func (w *Worker) Done() <-chan struct{} { return w.done }
