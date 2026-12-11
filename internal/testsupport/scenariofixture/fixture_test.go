package scenariofixture

import (
	"bufio"
	"context"
	"encoding/json"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/Zts0hg/foxharness/agent"
	"github.com/Zts0hg/foxharness/extension"
)

/* TestIndependentWorkerBuildAndInitialize proves registration in a separate executable. */
func TestIndependentWorkerBuildAndInitialize(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	binary := filepath.Join(t.TempDir(), "fixture-worker")
	build := exec.CommandContext(ctx, "go", "build", "-o", binary, "./worker")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("independent worker build: %v\n%s", err, output)
	}
	cmd := exec.CommandContext(ctx, binary)
	input, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	output, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { input.Close(); cmd.Process.Kill(); cmd.Wait() }()
	digest, err := extension.SchemaDigest(json.RawMessage(`{"type":"object"}`))
	if err != nil {
		t.Fatal(err)
	}
	descriptor := extension.Descriptor{Package: "fixture", Entries: []extension.Identity{{Name: "run", SchemaDigest: digest}}, Tools: []extension.Identity{{Name: "echo", SchemaDigest: digest}}}
	request := map[string]any{"jsonrpc": "2.0", "id": "h:1", "method": "initialize", "params": extension.Initialization{WireVersion: 1, HostAPI: agent.APIVersion, Package: "fixture", Expected: descriptor}}
	if err := json.NewEncoder(input).Encode(request); err != nil {
		t.Fatal(err)
	}
	line, err := bufio.NewReader(output).ReadBytes('\n')
	if err != nil {
		t.Fatal(err)
	}
	var response struct {
		Result extension.Descriptor `json:"result"`
		Error  json.RawMessage      `json:"error"`
	}
	if err := json.Unmarshal(line, &response); err != nil {
		t.Fatal(err)
	}
	if response.Error != nil || response.Result.Package != "fixture" || len(response.Result.Tools) != 1 {
		t.Fatalf("worker handshake=%s", line)
	}
}
