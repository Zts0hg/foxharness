package extensionproc

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Zts0hg/foxharness/agent"
	"github.com/Zts0hg/foxharness/extension"
)

/* processRegistration defines a technical workflow/tool fixture with no business role. */
func processRegistration() extension.Registration {
	schema := json.RawMessage(`{"type":"object"}`)
	return extension.Registration{Package: "fixture", Entries: []extension.EntryRegistration{{Name: "run", ArgumentsSchema: schema, Run: func(ctx context.Context, _ extension.Invocation, core extension.Core) (json.RawMessage, error) {
		result, err := core.Run(ctx, agent.RunRequest{Prompt: "fixture"})
		output, _ := json.Marshal(result.RunID)
		return output, err
	}}}, Tools: []extension.ToolRegistration{{Name: "echo", InputSchema: schema, Execute: func(ctx context.Context, call agent.ToolCall) (agent.ToolResult, error) {
		if call.CallID == "exit" {
			os.Exit(7)
		}
		if call.CallID == "wait" {
			var args struct {
				Marker string `json:"marker"`
			}
			if err := json.Unmarshal(call.Arguments, &args); err != nil {
				return agent.ToolResult{}, err
			}
			if err := os.WriteFile(args.Marker, []byte(call.SessionID+"/"+call.RunID), 0600); err != nil {
				return agent.ToolResult{}, err
			}
			<-ctx.Done()
			return agent.ToolResult{Text: call.CallID}, ctx.Err()
		}
		return agent.ToolResult{Text: call.CallID}, nil
	}}}}
}

/* TestWorkerProcessHelper serves or violates one isolated process contract. */
func TestWorkerProcessHelper(t *testing.T) {
	index := -1
	for i, arg := range os.Args {
		if arg == "--" {
			index = i
			break
		}
	}
	if index < 0 {
		return
	}
	mode := os.Args[index+1]
	switch mode {
	case "serve":
		if err := extension.Serve(context.Background(), os.Stdin, os.Stdout, processRegistration()); err != nil {
			os.Exit(3)
		}
		os.Exit(0)
	case "silent":
		time.Sleep(time.Minute)
	case "invalid-json":
		os.Stdout.WriteString("not json\n")
		time.Sleep(time.Minute)
	case "oversized":
		os.Stdout.Write(bytes.Repeat([]byte("x"), extension.MaxFrameBytes+2))
		time.Sleep(time.Minute)
	case "stderr":
		os.Stderr.Write(bytes.Repeat([]byte("x"), MaxStderrBytes+1))
		time.Sleep(time.Minute)
	case "exit":
		os.Exit(7)
	case "descendant":
		marker := os.Args[index+2]
		child := exec.Command(os.Args[0], "-test.run=^TestWorkerProcessHelper$", "--", "heartbeat", marker)
		child.Stdout = os.Stdout
		child.Stderr = os.Stderr
		if err := child.Start(); err != nil {
			os.Exit(9)
		}
		deadline := time.Now().Add(3 * time.Second)
		for {
			if _, err := os.Stat(marker); err == nil {
				break
			}
			if time.Now().After(deadline) {
				os.Exit(10)
			}
			time.Sleep(5 * time.Millisecond)
		}
		os.Exit(0)
	case "heartbeat":
		marker := os.Args[index+2]
		for {
			file, err := os.OpenFile(marker, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0600)
			if err != nil {
				os.Exit(11)
			}
			file.WriteString("x")
			file.Close()
			time.Sleep(5 * time.Millisecond)
		}
	case "unknown-response":
		os.Stdout.WriteString("{\"jsonrpc\":\"2.0\",\"id\":\"h:999\",\"result\":null}\n")
		time.Sleep(time.Minute)
	default:
		os.Exit(8)
	}
	os.Exit(0)
}

/* workerConfig starts the test executable from its existing opened build root. */
func workerConfig(t *testing.T, mode string) Config {
	t.Helper()
	binary, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(filepath.Dir(binary))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { root.Close() })
	descriptor, err := processRegistration().Descriptor()
	if err != nil {
		t.Fatal(err)
	}
	return Config{Root: root, Command: []string{"./" + filepath.Base(binary), "-test.run=^TestWorkerProcessHelper$", "--", mode}, Initialization: extension.Initialization{WireVersion: 1, HostAPI: agent.APIVersion, Package: "fixture", Generation: "fixture", Expected: descriptor}}
}

/* TestWorkerStartsInvokesAndCloses covers real correlated protocol and process ownership. */
func TestWorkerStartsInvokesAndCloses(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	w, err := Start(ctx, workerConfig(t, "serve"), extension.HostCallbacks{RunStage: func(context.Context, extension.CoreRunRequest) (agent.RunResult, error) {
		return agent.RunResult{RunID: "core-run", Status: agent.StatusSucceeded}, nil
	}})
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	result, err := w.Invoke(ctx, extension.Invocation{InvocationID: "inv", SessionID: "s", Entry: "run", Token: "token", Arguments: json.RawMessage(`{}`)})
	if err != nil || string(result) != `"core-run"` {
		t.Fatalf("workflow=%s %v", result, err)
	}
	tool, err := w.Execute(ctx, extension.Execution{ExecutionID: "execution", Tool: "echo", Call: agent.ToolCall{SessionID: "s", RunID: "r", CallID: "call", Arguments: json.RawMessage(`{}`)}})
	if err != nil || tool.Text != "call" {
		t.Fatalf("tool=%+v %v", tool, err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case <-w.Done():
	case <-ctx.Done():
		t.Fatal("worker resources not closed")
	}
	if _, err := w.Execute(ctx, extension.Execution{}); err == nil {
		t.Fatal("closed worker restarted")
	}
}

/* TestWorkerRejectsProtocolAndStartupFailures covers bounded failure cleanup. */
func TestWorkerRejectsProtocolAndStartupFailures(t *testing.T) {
	for _, mode := range []string{"invalid-json", "oversized", "stderr", "exit", "unknown-response", "missing", "mismatch", "silent"} {
		t.Run(mode, func(t *testing.T) {
			config := workerConfig(t, mode)
			if mode == "missing" {
				config.Command[0] = "./does-not-exist"
			}
			if mode == "mismatch" {
				config.Command[len(config.Command)-1] = "serve"
				config.Initialization.Expected.Tools[0].SchemaDigest = "different"
			}
			// Only the silent fixture tests an early deadline. Protocol fixtures
			// need time to launch and return the specific response under test.
			timeout := StartupTimeout
			if mode == "silent" {
				timeout = 200 * time.Millisecond
			}
			ctx, cancel := context.WithTimeout(context.Background(), timeout)
			defer cancel()
			start := time.Now()
			worker, err := Start(ctx, config, extension.HostCallbacks{})
			if worker != nil {
				worker.Close()
			}
			if err == nil {
				t.Fatal("invalid worker accepted")
			}
			if time.Since(start) > 7*time.Second {
				t.Fatalf("unbounded startup cleanup: %v", err)
			}
			if mode == "silent" && !errors.Is(err, context.DeadlineExceeded) {
				t.Fatalf("timeout identity lost: %v", err)
			}
			if mode == "invalid-json" && !strings.Contains(err.Error(), "JSON-RPC") {
				t.Fatalf("protocol rejection reason hidden: %v", err)
			}
		})
	}
}

/* TestProbeRejectsExecutionWithoutCallingCore keeps candidate mode side-effect free. */
func TestProbeRejectsExecutionWithoutCallingCore(t *testing.T) {
	config := workerConfig(t, "serve")
	config.Initialization.Probe = true
	calls := 0
	w, err := Start(context.Background(), config, extension.HostCallbacks{RunStage: func(context.Context, extension.CoreRunRequest) (agent.RunResult, error) {
		calls++
		return agent.RunResult{}, nil
	}})
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	_, err = w.Invoke(context.Background(), extension.Invocation{InvocationID: "inv", SessionID: "s", Entry: "run", Token: "token", Arguments: json.RawMessage(`{}`)})
	if err == nil || calls != 0 {
		t.Fatalf("probe permitted execution: calls=%d err=%v", calls, err)
	}
}
