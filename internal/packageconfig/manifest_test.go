package packageconfig

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/Zts0hg/vulpine/agent"
)

/*
manifestDocument supplies a new manifest document for each isolated case.
*/
func manifestDocument() map[string]any {
	return map[string]any{
		"manifestVersion": 1, "name": "sample", "version": "7.2.3",
		"hostApi": map[string]any{"minInclusive": "1.0.0", "maxExclusive": "2.0.0"},
		"skills":  []any{"skills"},
		"entries": []any{map[string]any{"name": "explain", "kind": "skill", "path": "skills/explain/SKILL.md"}},
	}
}

/*
manifestBytes encodes controlled input without involving source acquisition.
*/
func manifestBytes(t *testing.T, document map[string]any) []byte {
	t.Helper()
	data, err := json.Marshal(document)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

/*
workerEntryDocument supplies an object-argument workflow declaration.
*/
func workerEntryDocument() map[string]any {
	return map[string]any{"name": "compose", "kind": "worker", "argumentsSchema": map[string]any{"type": "object"}}
}

/*
toolDocument supplies a local tool identity independent of entry identity.
*/
func toolDocument(name string) map[string]any {
	return map[string]any{"name": name, "description": "Controlled fixture tool", "inputSchema": map[string]any{"type": "object"}}
}

/*
TestManifestSupportedForms covers T006-S01 without requiring a worker process.
*/
func TestManifestSupportedForms(t *testing.T) {
	for _, name := range []string{"skills_only", "worker_only", "mixed", "tool_only"} {
		t.Run(name, func(t *testing.T) {
			document := manifestDocument()
			switch name {
			case "skills_only":
				delete(document, "entries")
			case "worker_only":
				delete(document, "skills")
				document["entries"] = []any{workerEntryDocument()}
				document["worker"] = map[string]any{"command": []string{"./sample-worker"}}
			case "mixed":
				document["entries"] = append(document["entries"].([]any), workerEntryDocument())
				document["tools"] = []any{toolDocument("explain")}
				document["worker"] = map[string]any{"command": []string{"./sample-worker"}}
			case "tool_only":
				delete(document, "skills")
				delete(document, "entries")
				document["tools"] = []any{toolDocument("echo")}
				document["worker"] = map[string]any{"command": []string{"python3", "worker.py"}}
			}
			manifest, err := ParseManifest(manifestBytes(t, document))
			if err != nil {
				t.Fatal(err)
			}
			if err := manifest.Validate(""); err != nil {
				t.Fatalf("default host API %s rejected supported form: %v", agent.APIVersion, err)
			}
			if manifest.Version != "7.2.3" || EntryID(manifest.Name, "explain") != "sample:explain" ||
				ToolExecutionName(manifest.Name, "explain") != "fxp_sample__explain" {
				t.Fatalf("manifest identities = %#v", manifest)
			}
		})
	}
}

/*
TestManifestEntryOptions preserves supported configuration and empty tools.
*/
func TestManifestEntryOptions(t *testing.T) {
	for _, explicitEmpty := range []bool{false, true} {
		t.Run(map[bool]string{false: "inherit_tools", true: "deny_all_tools"}[explicitEmpty], func(t *testing.T) {
			document := manifestDocument()
			entry := document["entries"].([]any)[0].(map[string]any)
			entry["instructions"] = "prompts/context.md"
			options := map[string]any{"model": "configured-model", "effort": "high", "maxTurns": 12, "timeout": int64(time.Second)}
			if explicitEmpty {
				options["allowedTools"] = []string{}
			}
			entry["options"] = options
			manifest, err := ParseManifest(manifestBytes(t, document))
			if err != nil {
				t.Fatal(err)
			}
			got := manifest.Entries[0]
			if got.Instructions != "prompts/context.md" || got.Options == nil || got.Options.Model != "configured-model" ||
				got.Options.Effort != "high" || got.Options.MaxTurns == nil || *got.Options.MaxTurns != 12 ||
				got.Options.Timeout == nil || *got.Options.Timeout != time.Second {
				t.Fatalf("entry options = %#v", got)
			}
			if (got.Options.AllowedTools != nil) != explicitEmpty || len(got.Options.AllowedTools) != 0 {
				t.Fatalf("tools = %#v, explicit empty = %v", got.Options.AllowedTools, explicitEmpty)
			}
			encoded, err := json.Marshal(manifest)
			if err != nil {
				t.Fatal(err)
			}
			reparsed, err := ParseManifest(encoded)
			if err != nil || (reparsed.Entries[0].Options.AllowedTools != nil) != explicitEmpty {
				t.Fatalf("round trip = %#v/%v", reparsed, err)
			}
		})
	}
}

/*
TestManifestVersionCompatibility covers T006-S02 interval and version identity.
*/
func TestManifestVersionCompatibility(t *testing.T) {
	manifest, err := ParseManifest(manifestBytes(t, manifestDocument()))
	if err != nil {
		t.Fatal(err)
	}
	for _, testCase := range []struct {
		host string
		ok   bool
	}{
		{host: "", ok: true}, {host: "1.0.0", ok: true}, {host: "1.99.99", ok: true},
		{host: "0.99.99"}, {host: "2.0.0"}, {host: "1.0"}, {host: "1.0.0-beta"}, {host: "^1.0.0"},
	} {
		t.Run("host_"+testCase.host, func(t *testing.T) {
			if err := manifest.Validate(testCase.host); (err == nil) != testCase.ok {
				t.Fatalf("Validate(%q) = %v, success wanted = %v", testCase.host, err, testCase.ok)
			}
		})
	}
	for _, testCase := range []struct{ name, version, min, max string }{
		{name: "missing_package_version", min: "1.0.0", max: "2.0.0"},
		{name: "package_selector", version: "~7.2.3", min: "1.0.0", max: "2.0.0"},
		{name: "package_prerelease", version: "7.2.3-rc1", min: "1.0.0", max: "2.0.0"},
		{name: "missing_minimum", version: "7.2.3", max: "2.0.0"},
		{name: "empty_range", version: "7.2.3", min: "1.0.0", max: "1.0.0"},
		{name: "reversed_range", version: "7.2.3", min: "2.0.0", max: "1.0.0"},
		{name: "malformed_range", version: "7.2.3", min: "1.0", max: "2.0.0"},
		{name: "overflow", version: "18446744073709551616.0.0", min: "1.0.0", max: "2.0.0"},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			document := manifestDocument()
			document["version"] = testCase.version
			document["hostApi"] = map[string]any{"minInclusive": testCase.min, "maxExclusive": testCase.max}
			if _, err := ParseManifest(manifestBytes(t, document)); err == nil {
				t.Fatal("invalid fixed version/range accepted")
			}
		})
	}
}

/*
TestManifestInvalidDeclarations covers T006-S03 strict structural validation.
*/
func TestManifestInvalidDeclarations(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(map[string]any)
	}{
		{"unsupported_manifest", func(d map[string]any) { d["manifestVersion"] = 2 }},
		{"unknown_execution_field", func(d map[string]any) { d["install"] = "run a script" }},
		{"invalid_name", func(d map[string]any) { d["name"] = "Sample" }},
		{"reserved_name", func(d map[string]any) { d["name"] = "vulpine" }},
		{"long_name", func(d map[string]any) { d["name"] = strings.Repeat("p", 25) }},
		{"duplicate_entries", func(d map[string]any) { d["entries"] = []any{d["entries"].([]any)[0], d["entries"].([]any)[0]} }},
		{"duplicate_tools", func(d map[string]any) {
			d["worker"] = map[string]any{"command": []string{"worker"}}
			d["tools"] = []any{toolDocument("echo"), toolDocument("echo")}
		}},
		{"unknown_kind", func(d map[string]any) { d["entries"].([]any)[0].(map[string]any)["kind"] = "arbitrary" }},
		{"entry_colon", func(d map[string]any) { d["entries"].([]any)[0].(map[string]any)["name"] = "bad:name" }},
		{"long_entry", func(d map[string]any) { d["entries"].([]any)[0].(map[string]any)["name"] = strings.Repeat("e", 33) }},
		{"undeclared_skill", func(d map[string]any) { d["entries"].([]any)[0].(map[string]any)["path"] = "other/task/SKILL.md" }},
		{"sibling_skill_root", func(d map[string]any) {
			d["entries"].([]any)[0].(map[string]any)["path"] = "skills-other/task/SKILL.md"
		}},
		{"escaping_skill", func(d map[string]any) { d["skills"] = []string{"../outside"} }},
		{"absolute_instruction", func(d map[string]any) { d["entries"].([]any)[0].(map[string]any)["instructions"] = "/outside" }},
		{"worker_without_process", func(d map[string]any) { d["entries"] = []any{workerEntryDocument()} }},
		{"tool_without_process", func(d map[string]any) { d["tools"] = []any{toolDocument("echo")} }},
		{"empty_command", func(d map[string]any) { d["worker"] = map[string]any{"command": []string{}} }},
		{"empty_executable", func(d map[string]any) { d["worker"] = map[string]any{"command": []string{""}} }},
		{"nul_argument", func(d map[string]any) { d["worker"] = map[string]any{"command": []string{"worker", "\x00"}} }},
		{"null_command_argument", func(d map[string]any) { d["worker"] = map[string]any{"command": []any{"worker", nil}} }},
		{"negative_turn_bound", func(d map[string]any) {
			d["entries"].([]any)[0].(map[string]any)["options"] = map[string]any{"maxTurns": -1}
		}},
		{"zero_timeout", func(d map[string]any) {
			d["entries"].([]any)[0].(map[string]any)["options"] = map[string]any{"timeout": 0}
		}},
		{"unknown_option", func(d map[string]any) {
			d["entries"].([]any)[0].(map[string]any)["options"] = map[string]any{"replaceRuntime": true}
		}},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			document := manifestDocument()
			testCase.mutate(document)
			if _, err := ParseManifest(manifestBytes(t, document)); err == nil {
				t.Fatal("invalid declaration accepted")
			}
		})
	}
	for _, input := range []string{"null", "[]", "{}{}", "{} trailing"} {
		t.Run("invalid_document_"+input, func(t *testing.T) {
			if _, err := ParseManifest([]byte(input)); err == nil {
				t.Fatal("invalid document accepted")
			}
		})
	}
}

/*
TestManifestBoundaries covers T006-S04 exact size and provider-safe name limits.
*/
func TestManifestBoundaries(t *testing.T) {
	document := manifestDocument()
	document["name"] = strings.Repeat("p", 24)
	entry := document["entries"].([]any)[0].(map[string]any)
	entry["name"] = strings.Repeat("e", 32)
	document["worker"] = map[string]any{"command": []string{"worker"}}
	document["tools"] = []any{toolDocument(strings.Repeat("t", 32))}
	data := manifestBytes(t, document)
	atLimit := append(append([]byte(nil), data...), []byte(strings.Repeat(" ", MaxManifestBytes-len(data)))...)
	manifest, err := ParseManifest(atLimit)
	if err != nil {
		t.Fatal(err)
	}
	if got := len(ToolExecutionName(manifest.Name, manifest.Tools[0].Name)); got != 62 {
		t.Fatalf("maximum tool execution name length = %d, want 62", got)
	}
	if _, err := ParseManifest(append(atLimit, ' ')); err == nil {
		t.Fatal("manifest over 1 MiB accepted")
	}
	document["tools"] = []any{toolDocument(strings.Repeat("t", 33))}
	if _, err := ParseManifest(manifestBytes(t, document)); err == nil {
		t.Fatal("overlong tool accepted")
	}
}
