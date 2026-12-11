/* Package main provides an independently built technical worker fixture. */
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/Zts0hg/foxharness/agent"
	"github.com/Zts0hg/foxharness/extension"
)

/* main serves only protocol output; diagnostics use stderr. */
func main() {
	if len(os.Args) > 1 && os.Args[1] == "--probe-core" {
		probeCore()
		return
	}
	schema := json.RawMessage(`{"type":"object"}`)
	r := extension.Registration{Package: "fixture", Entries: []extension.EntryRegistration{{Name: "run", ArgumentsSchema: schema, Run: run}}, Tools: []extension.ToolRegistration{{Name: "echo", InputSchema: schema, Execute: echo}}}
	for _, argument := range os.Args[1:] {
		if argument == "--two-stage" {
			r.Entries[0].Run = twoStages
		}
		if argument == "--tool-only" {
			r.Entries = nil
		}
		if strings.HasPrefix(argument, "--package=") {
			r.Package = strings.TrimPrefix(argument, "--package=")
		}
	}
	if err := extension.Serve(context.Background(), os.Stdin, os.Stdout, r); err != nil && !errors.Is(err, io.EOF) {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

/* probeCore attempts an unauthorized stage during initialization as a boundary fixture. */
func probeCore() {
	decoder := json.NewDecoder(os.Stdin)
	encoder := json.NewEncoder(os.Stdout)
	var initialization struct {
		ID string `json:"id"`
	}
	if err := decoder.Decode(&initialization); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	request := map[string]any{"jsonrpc": "2.0", "id": "w:1", "method": "core.run", "params": extension.CoreRunRequest{InvocationID: "forbidden", Token: "forbidden", Request: agent.RunRequest{Prompt: "must not run"}}}
	if err := encoder.Encode(request); err != nil {
		os.Exit(1)
	}
	var response struct {
		Error *extension.RPCError `json:"error"`
	}
	if err := decoder.Decode(&response); err != nil {
		os.Exit(1)
	}
	message := "probe core request was unexpectedly accepted"
	if response.Error != nil && response.Error.Data.Failure != nil {
		message = "probe core request refused: " + string(response.Error.Data.Failure.Code)
	}
	encoder.Encode(map[string]any{"jsonrpc": "2.0", "id": initialization.ID, "error": &extension.RPCError{Code: -32000, Message: message}})
	io.Copy(io.Discard, os.Stdin)
}

/* run exercises one host-owned stage without implementing an agent loop. */
func run(ctx context.Context, invocation extension.Invocation, core extension.Core) (json.RawMessage, error) {
	result, err := core.Run(ctx, agent.RunRequest{Prompt: "Execute the fixture stage", Options: invocation.Options})
	output, marshalErr := json.Marshal(result.RunID)
	return output, errors.Join(err, marshalErr)
}

/* twoStages exercises sequential host-owned work and nonterminal progress on one process. */
func twoStages(ctx context.Context, invocation extension.Invocation, core extension.Core) (json.RawMessage, error) {
	ids := make([]string, 0, 2)
	for stage := 0; stage < 2; stage++ {
		if err := core.Progress(ctx, json.RawMessage(`{"phase":"stage"}`)); err != nil {
			return nil, err
		}
		result, err := core.Run(ctx, agent.RunRequest{Prompt: fmt.Sprintf("Execute fixture stage %d", stage+1), Options: invocation.Options})
		ids = append(ids, result.RunID)
		if err != nil {
			output, marshalErr := json.Marshal(ids)
			return output, errors.Join(err, marshalErr)
		}
	}
	return json.Marshal(ids)
}

/* echo returns structured tool input and correlated call identity. */
func echo(_ context.Context, call agent.ToolCall) (agent.ToolResult, error) {
	if call.CallID == "fixture-exit" {
		os.Exit(7)
	}
	var input struct {
		Correlation bool `json:"correlation"`
	}
	if json.Unmarshal(call.Arguments, &input) == nil && input.Correlation {
		raw, err := json.Marshal(call)
		return agent.ToolResult{Text: string(raw), Structured: call.Arguments}, err
	}
	return agent.ToolResult{Text: call.CallID, Structured: call.Arguments}, nil
}
