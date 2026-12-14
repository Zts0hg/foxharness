package packageconfig

import (
	"encoding/json"
	"strings"
	"testing"
)

/* TestCompileRejectsNonProgressingReferences checks compiler rejection only, never evaluating a cyclic declaration. */
func TestCompileRejectsNonProgressingReferences(t *testing.T) {
	for _, tc := range []struct{ name, source string }{
		{"direct", `{"$ref":"#"}`},
		{"pointer", `{"$defs":{"a/b":{"$ref":"#/$defs/a~1b"}},"$ref":"#/$defs/a~1b"}`},
		{"indirect", `{"$defs":{"left":{"$anchor":"left","$ref":"#/$defs/right"},"right":{"anyOf":[{"$ref":"#left"},false]}},"$ref":"#left"}`},
		{"embedded_id", `{"$id":"https://example.test/root","$defs":{"x":{"$id":"child","$ref":"https://example.test/root"}},"$ref":"child"}`},
		{"dynamic", `{"$dynamicAnchor":"node","allOf":[{"$dynamicRef":"#node"}]}`},
		{"dependent", `{"dependentSchemas":{"x":{"$ref":"#"}}}`},
		{"conditional", `{"if":{"type":"integer"},"then":{"not":{"$ref":"#"}}}`},
		{"nested", `{"properties":{"x":{"$ref":"#/properties/x"}}}`},
		{"missing_pointer", `{"$ref":"#/not"}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := CompileSchema([]byte(tc.source)); err == nil {
				t.Fatal("accepted reference without a terminating target")
			}
		})
	}
}

/* TestCompilePreservesProductiveReferences checks recursive descent through properties and array items. */
func TestCompilePreservesProductiveReferences(t *testing.T) {
	for _, tc := range []struct{ name, source, value string }{
		{"object", `{"type":"object","properties":{"child":{"$ref":"#"}}}`, `{"child":{"child":{}}}`},
		{"array", `{"type":"array","items":{"$ref":"#"}}`, `[[[]],[]]`},
		{"dynamic", `{"$dynamicAnchor":"node","type":"object","properties":{"child":{"$dynamicRef":"#node"}}}`, `{"child":{}}`},
		{"anchor", `{"$defs":{"elem":{"$anchor":"elem","type":"integer"}},"allOf":[{"$ref":"#elem"},{"$ref":"#/$defs/elem"}]}`, `7`},
		{"embedded", `{"$id":"https://example.test/root","$defs":{"child":{"$id":"other","$defs":{"x":{"type":"object","$anchor":"x"}},"$ref":"#/$defs/x"}},"allOf":[{"$ref":"other"},{"$ref":"other#x"}]}`, `{}`},
		{"data", `{"examples":[{"$ref":"#"}],"default":{"$ref":"#"}}`, `{}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			schema, err := CompileSchema([]byte(tc.source))
			if err != nil {
				t.Fatal(err)
			}
			if err := schema.Validate([]byte(tc.value)); err != nil {
				t.Fatal(err)
			}
		})
	}
}

/* TestWorkerSchemaMustAdmitObjects rejects explicit shape mismatches before activating a workflow. */
func TestWorkerSchemaMustAdmitObjects(t *testing.T) {
	for _, tc := range []struct {
		source string
		valid  bool
	}{
		{`{"type":"integer"}`, false},
		{`{"type":["array","string"]}`, false},
		{`{"$defs":{"args":{"type":"array"}},"$ref":"#/$defs/args"}`, false},
		{`{"allOf":[{},{"type":"number"}]}`, false},
		{`{"anyOf":[{"type":"boolean"},{"type":"string"}]}`, false},
		{`false`, false},
		{`{"const":42}`, false},
		{`{"enum":[1,2]}`, false},
		{`true`, true},
		{`{}`, true},
		{`{"type":["array","object"]}`, true},
		{`{"oneOf":[{"type":"string"},{"type":"object","required":["x"]}]}`, true},
		{`{"enum":[1,{"x":2}]}`, true},
		{`{"type":"object","properties":{"count":{"type":"integer"}},"required":["count"]}`, true},
	} {
		t.Run(tc.source, func(t *testing.T) {
			document := manifestDocument()
			document["worker"] = map[string]any{"command": []string{"./worker"}}
			entry := workerEntryDocument()
			entry["argumentsSchema"] = json.RawMessage(tc.source)
			document["entries"] = []any{entry}
			_, err := ParseManifest(manifestBytes(t, document))
			if (err == nil) != tc.valid || (err != nil && !strings.Contains(err.Error(), `entry "compose" argumentsSchema`)) {
				t.Fatalf("argumentsSchema %s allowed=%v, error=%v", tc.source, tc.valid, err)
			}
			tool := toolDocument("echo")
			tool["inputSchema"] = json.RawMessage(tc.source)
			document["tools"] = []any{tool}
			delete(document, "entries")
			if _, err := ParseManifest(manifestBytes(t, document)); err != nil {
				t.Fatalf("tool shape restriction: %v", err)
			}
		})
	}
}
