package packageconfig_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/Zts0hg/foxharness/internal/packageconfig"
)

/*
TestCompileSchemaLocalReferences covers T007-S01 through the reusable boundary.
*/
func TestCompileSchemaLocalReferences(t *testing.T) {
	raw := []byte(`{"$schema":"https://json-schema.org/draft/2020-12/schema","$id":"https://example.test/root","type":"object","$defs":{"count":{"$anchor":"count","type":"integer","minimum":0}},"properties":{"count":{"$ref":"#count"},"other":{"$ref":"#/$defs/count"}},"required":["count"],"additionalProperties":false}`)
	original := bytes.Clone(raw)
	schema, err := packageconfig.CompileSchema(raw)
	if err != nil {
		t.Fatal(err)
	}
	for _, testCase := range []struct {
		name, input string
		valid       bool
	}{
		{name: "matching", input: `{"count":2,"other":3}`, valid: true},
		{name: "missing_required", input: `{}`},
		{name: "negative", input: `{"count":-1}`},
		{name: "fraction", input: `{"count":1.5}`},
		{name: "string_not_number", input: `{"count":"2"}`},
		{name: "unknown_property", input: `{"count":2,"unexpected":true}`},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			arguments := []byte(testCase.input)
			before := bytes.Clone(arguments)
			if err := schema.Validate(arguments); (err == nil) != testCase.valid {
				t.Fatalf("Validate(%s) = %v; valid wanted %v", arguments, err, testCase.valid)
			}
			if !bytes.Equal(arguments, before) {
				t.Fatal("validation rewrote arguments")
			}
		})
	}
	if !bytes.Equal(raw, original) {
		t.Fatal("compilation rewrote schema source")
	}
	copy(raw, bytes.Repeat([]byte{'x'}, len(raw)))
	if err := schema.Validate([]byte(`{"count":4}`)); err != nil {
		t.Fatalf("compiled schema retained caller-owned source: %v", err)
	}
}

/*
TestCompileSchemaBooleanAndRootShape distinguishes boolean schemas from null.
*/
func TestCompileSchemaBooleanAndRootShape(t *testing.T) {
	for _, testCase := range []struct {
		source string
		valid  bool
	}{{"true", true}, {"false", false}} {
		schema, err := packageconfig.CompileSchema([]byte(testCase.source))
		if err != nil {
			t.Fatalf("boolean schema %s: %v", testCase.source, err)
		}
		if err := schema.Validate([]byte(`null`)); (err == nil) != testCase.valid {
			t.Fatalf("boolean schema %s accepted=%v", testCase.source, err == nil)
		}
	}
	for _, source := range []string{`null`, `[]`, `"schema"`, `42`, ``, `{} {}`} {
		if _, err := packageconfig.CompileSchema([]byte(source)); err == nil {
			t.Fatalf("invalid root schema accepted: %q", source)
		}
	}
	var missing *packageconfig.CompiledSchema
	if err := missing.Validate([]byte(`{}`)); err == nil {
		t.Fatal("nil compiled schema accepted input")
	}
}

/*
TestCompileSchemaRejectsMalformedKeywords verifies raw metaschema checks before
lossy typed unmarshaling or the pinned resolver's incomplete structural checks.
*/
func TestCompileSchemaRejectsMalformedKeywords(t *testing.T) {
	for _, testCase := range []struct{ name, source string }{
		{"unknown_type", `{"type":"not-a-type"}`},
		{"empty_types", `{"type":[]}`},
		{"duplicate_types", `{"type":["object","object"]}`},
		{"negative_length", `{"minLength":-1}`},
		{"zero_multiple", `{"multipleOf":0}`},
		{"noninteger_length", `{"maxLength":1.5}`},
		{"duplicate_required", `{"required":["x","x"]}`},
		{"required_not_string", `{"required":[null]}`},
		{"nested_null_property", `{"properties":{"x":null}}`},
		{"nested_null_items", `{"items":null}`},
		{"array_items_draft7", `{"items":[{}]}`},
		{"empty_allof", `{"allOf":[]}`},
		{"invalid_pattern", `{"pattern":"["}`},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			if _, err := packageconfig.CompileSchema([]byte(testCase.source)); err == nil {
				t.Fatalf("invalid keyword accepted: %s", testCase.source)
			}
		})
	}
}

/*
TestCompileSchemaDraftAndVocabulary covers T007-S02 without interpreting data
inside annotations as nested schema declarations.
*/
func TestCompileSchemaDraftAndVocabulary(t *testing.T) {
	for _, testCase := range []struct{ name, source string }{
		{"root_old_draft", `{"$schema":"http://json-schema.org/draft-07/schema#"}`},
		{"empty_draft", `{"$schema":""}`},
		{"unknown_draft", `{"$schema":"https://example.test/custom-meta"}`},
		{"nested_old_draft", `{"properties":{"x":{"$schema":"http://json-schema.org/draft-07/schema#"}}}`},
		{"defs_required_vocabulary", `{"$defs":{"x":{"$vocabulary":{"https://example.test/vocab":true}}}}`},
		{"root_required_vocabulary", `{"$schema":"https://json-schema.org/draft/2020-12/schema","$vocabulary":{"https://example.test/vocab":true}}`},
		{"required_format_assertion", `{"$vocabulary":{"https://json-schema.org/draft/2020-12/vocab/format-assertion":true}}`},
		{"invalid_vocabulary_value", `{"$vocabulary":{"https://example.test/vocab":"yes"}}`},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			if _, err := packageconfig.CompileSchema([]byte(testCase.source)); err == nil {
				t.Fatalf("unsupported declaration accepted: %s", testCase.source)
			}
		})
	}
	for _, source := range []string{
		`{"$vocabulary":{"https://json-schema.org/draft/2020-12/vocab/core":true}}`,
		`{"properties":{"x":{"$vocabulary":{"https://example.test/optional":false}}}}`,
		`{"properties":{"$schema":{"type":"string"},"$vocabulary":{"type":"boolean"}}}`,
		`{"default":{"$schema":"invalid","$ref":"https://example.test/schema","$vocabulary":{"https://example.test/vocab":true}},"examples":[{"$schema":"invalid"}],"const":{"$schema":"invalid"},"enum":[{"$vocabulary":{"https://example.test/vocab":true}}]}`,
		`{"dependentRequired":{"x":["$schema","$vocabulary"]}}`,
	} {
		raw := []byte(source)
		before := bytes.Clone(raw)
		if _, err := packageconfig.CompileSchema(raw); err != nil {
			t.Fatalf("data/optional vocabulary rejected: %s: %v", source, err)
		}
		if !bytes.Equal(raw, before) {
			t.Fatal("private dialect normalization mutated raw declaration")
		}
	}
}

/*
TestCompileSchemaChecksOnlySchemaPositions covers every supported nested schema
form while keeping annotations and dependency string arrays as ordinary data.
*/
func TestCompileSchemaChecksOnlySchemaPositions(t *testing.T) {
	bad := json.RawMessage(`{"$schema":"http://json-schema.org/draft-07/schema#"}`)
	for _, keyword := range []string{"$defs", "definitions", "properties", "patternProperties", "dependentSchemas"} {
		t.Run(keyword, func(t *testing.T) {
			raw, _ := json.Marshal(map[string]any{keyword: map[string]any{"x": bad}})
			if _, err := packageconfig.CompileSchema(raw); err == nil {
				t.Fatalf("unsupported draft hidden under %s", keyword)
			}
		})
	}
	for _, keyword := range []string{"allOf", "anyOf", "oneOf", "prefixItems"} {
		t.Run(keyword, func(t *testing.T) {
			raw, _ := json.Marshal(map[string]any{keyword: []any{bad}})
			if _, err := packageconfig.CompileSchema(raw); err == nil {
				t.Fatalf("unsupported draft hidden under %s", keyword)
			}
		})
	}
	for _, keyword := range []string{"items", "contains", "additionalProperties", "propertyNames", "unevaluatedItems", "unevaluatedProperties", "not", "if", "then", "else", "contentSchema", "additionalItems"} {
		t.Run(keyword, func(t *testing.T) {
			raw, _ := json.Marshal(map[string]any{keyword: bad})
			if _, err := packageconfig.CompileSchema(raw); err == nil {
				t.Fatalf("unsupported draft hidden under %s", keyword)
			}
		})
	}
	if _, err := packageconfig.CompileSchema([]byte(`{"dependencies":{"x":{"$schema":"http://json-schema.org/draft-07/schema#"}}}`)); err == nil {
		t.Fatal("unsupported draft hidden under schema-valued legacy dependency")
	}
}

/*
TestCompileSchemaCannotLoadExternalReferences separates trusted meta initialization
from user compilation, including references to an embedded meta-schema's URI.
*/
func TestCompileSchemaCannotLoadExternalReferences(t *testing.T) {
	var hits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { hits.Add(1); _, _ = w.Write([]byte(`true`)) }))
	defer server.Close()
	for _, ref := range []string{server.URL + "/schema", "file:///untrusted/schema.json", "https://json-schema.org/draft/2020-12/schema", "other.json", "#/$defs/missing"} {
		raw, _ := json.Marshal(map[string]any{"$ref": ref})
		if _, err := packageconfig.CompileSchema(raw); err == nil {
			t.Fatalf("unresolved/external reference accepted: %s", ref)
		}
	}
	nested, _ := json.Marshal(map[string]any{"$defs": map[string]any{"unused": map[string]any{"$ref": server.URL + "/unused"}}})
	if _, err := packageconfig.CompileSchema(nested); err == nil {
		t.Fatal("unresolved reference in unused definition accepted")
	}
	if hits.Load() != 0 {
		t.Fatalf("schema compilation performed %d HTTP fetches", hits.Load())
	}
	local := []byte(`{"$id":"https://example.test/tree","type":"object","properties":{"child":{"$ref":"https://example.test/tree"}}}`)
	schema, err := packageconfig.CompileSchema(local)
	if err != nil {
		t.Fatalf("same-document absolute ID is not an external load: %v", err)
	}
	if err := schema.Validate([]byte(`{"child":{}}`)); err != nil {
		t.Fatal(err)
	}
}

/*
TestCompiledSchemaBoundsAndAnnotations covers T007-S03 and leaves caller bytes
unchanged instead of applying defaults or asserting format/content annotations.
*/
func TestCompiledSchemaBoundsAndAnnotations(t *testing.T) {
	padded := func(value string, size int) []byte { return []byte(value + strings.Repeat(" ", size-len(value))) }
	atLimit := padded("true", packageconfig.MaxSchemaBytes)
	schema, err := packageconfig.CompileSchema(atLimit)
	if err != nil {
		t.Fatalf("schema at exact byte limit: %v", err)
	}
	if _, err := packageconfig.CompileSchema(append(atLimit, ' ')); err == nil {
		t.Fatal("oversized schema accepted after whitespace trimming")
	}
	arguments := padded("{}", packageconfig.MaxArgumentsBytes)
	if err := schema.Validate(arguments); err != nil {
		t.Fatalf("arguments at exact byte limit: %v", err)
	}
	if err := schema.Validate(append(arguments, ' ')); err == nil {
		t.Fatal("oversized arguments accepted after whitespace trimming")
	}
	for _, invalid := range []string{``, `{} {}`, `{"x":`, `1e400`} {
		if err := schema.Validate([]byte(invalid)); err == nil {
			t.Fatalf("invalid/out-of-range JSON accepted: %q", invalid)
		}
	}
	raw := []byte(`{"type":"object","properties":{"x":{"type":"integer","default":"invalid but annotation only"},"email":{"type":"string","format":"email"},"blob":{"type":"string","contentEncoding":"base64","contentMediaType":"application/json","contentSchema":{"type":"object"}}}}`)
	original := bytes.Clone(raw)
	annotated, err := packageconfig.CompileSchema(raw)
	if err != nil {
		t.Fatalf("annotation was asserted during compilation: %v", err)
	}
	for _, input := range []string{`{}`, `{"email":"not an email","blob":"not base64"}`} {
		bytesIn := []byte(input)
		before := bytes.Clone(bytesIn)
		if err := annotated.Validate(bytesIn); err != nil {
			t.Fatalf("annotation asserted: %v", err)
		}
		if !bytes.Equal(bytesIn, before) {
			t.Fatal("defaults/content validation rewrote argument bytes")
		}
	}
	if !bytes.Equal(raw, original) {
		t.Fatal("compilation rewrote raw annotations")
	}
}

/*
TestCompiledSchemaConcurrentValidation checks reusable read-only compilation.
*/
func TestCompiledSchemaConcurrentValidation(t *testing.T) {
	schema, err := packageconfig.CompileSchema([]byte(`{"type":"integer","minimum":0}`))
	if err != nil {
		t.Fatal(err)
	}
	var group sync.WaitGroup
	for i := 0; i < 8; i++ {
		group.Add(1)
		go func() {
			defer group.Done()
			for n := 0; n < 10; n++ {
				if err := schema.Validate([]byte(`2`)); err != nil {
					t.Error(err)
				}
			}
		}()
	}
	group.Wait()
}
