package packageconfig

import (
	"encoding/json"
	"strings"
	"testing"
)

/*
TestManifestCompilesSchemaDeclarations rejects invalid schemas before resources
or worker execution, rather than treating valid JSON shape as schema validity.
*/
func TestManifestCompilesSchemaDeclarations(t *testing.T) {
	for _, testCase := range []struct {
		name, schema string
		tool         bool
	}{
		{name: "worker_invalid_type", schema: `{"type":"not-a-type"}`},
		{name: "worker_old_draft", schema: `{"$schema":"http://json-schema.org/draft-07/schema#"}`},
		{name: "tool_negative_length", schema: `{"minLength":-1}`, tool: true},
		{name: "tool_nested_null", schema: `{"properties":{"x":null}}`, tool: true},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			document := manifestDocument()
			document["worker"] = map[string]any{"command": []string{"./worker"}}
			label := `entry "compose" argumentsSchema`
			if testCase.tool {
				declaration := toolDocument("echo")
				declaration["inputSchema"] = json.RawMessage(testCase.schema)
				document["tools"] = []any{declaration}
				label = `tool "echo" inputSchema`
			} else {
				declaration := workerEntryDocument()
				declaration["argumentsSchema"] = json.RawMessage(testCase.schema)
				document["entries"] = []any{declaration}
			}
			if _, err := ParseManifest(manifestBytes(t, document)); err == nil || !strings.Contains(err.Error(), label) {
				t.Fatalf("ParseManifest must reject and attribute invalid schema to %s; got %v", label, err)
			}
		})
	}
	manifest, err := ParseManifest(manifestBytes(t, manifestDocument()))
	if err != nil {
		t.Fatal(err)
	}
	manifest.Worker = &Worker{Command: []string{"./worker"}}
	manifest.Tools = []Tool{{Name: "echo", InputSchema: json.RawMessage(`{"multipleOf":0}`)}}
	if err := manifest.Validate(""); err == nil {
		t.Fatal("Manifest.Validate accepted an invalid programmatically supplied schema")
	}
}
