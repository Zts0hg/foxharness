package packageconfig

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/Zts0hg/vulpine/agent"
)

/*
MaxManifestBytes bounds an encoded manifest before decoding or resource effects.
*/
const MaxManifestBytes = 1 << 20

/*
Manifest declares one independent scenario package and its explicit capabilities.
*/
type Manifest struct {
	/* ManifestVersion identifies the manifest format, currently 1. */
	ManifestVersion int `json:"manifestVersion"`
	/* Name is the package identity shared by both availability scopes. */
	Name string `json:"name"`
	/* Version is the package release, independent of the host API version. */
	Version string `json:"version"`
	/* HostAPI declares the supported host-interface interval. */
	HostAPI VersionRange `json:"hostApi"`
	/* Skills lists relative skill-directory resources, including auxiliary skills. */
	Skills []string `json:"skills,omitempty"`
	/* Entries explicitly publishes scenario entry points. */
	Entries []Entry `json:"entries,omitempty"`
	/* Tools declares local tool identities, distinct from scenario entry names. */
	Tools []Tool `json:"tools,omitempty"`
	/* Worker optionally supplies executable scenario and tool implementations. */
	Worker *Worker `json:"worker,omitempty"`
}

/*
Entry declares a skill-backed or worker-backed public scenario endpoint.
*/
type Entry struct {
	/* Name is the local entry identity within the package. */
	Name string `json:"name"`
	/* Kind is skill or worker. */
	Kind string `json:"kind"`
	/* Path selects a declared SKILL.md resource for skill entries. */
	Path string `json:"path,omitempty"`
	/* ArgumentsSchema retains a worker entry's JSON schema declaration. */
	ArgumentsSchema json.RawMessage `json:"argumentsSchema,omitempty"`
	/* Instructions optionally selects a supplemental instruction resource. */
	Instructions string `json:"instructions,omitempty"`
	/* Options supplies supported defaults without enlarging caller ceilings. */
	Options *agent.RunOptions `json:"options,omitempty"`
}

/*
Tool declares an untrusted package tool without permission or parallelism claims.
*/
type Tool struct {
	/* Name is the local tool identity, mapped to its host execution name. */
	Name string `json:"name"`
	/* Description explains the tool's supported behavior. */
	Description string `json:"description"`
	/* InputSchema retains the tool's JSON schema declaration. */
	InputSchema json.RawMessage `json:"inputSchema"`
}

/*
Worker supplies a shell-free command array; runtime prerequisites are probed later.
*/
type Worker struct {
	/* Command contains the executable or interpreter followed by exact arguments. */
	Command []string `json:"command"`
}

/*
UnmarshalJSON requires actual JSON strings in the command array instead of
silently converting null arguments into empty strings.
*/
func (w *Worker) UnmarshalJSON(data []byte) error {
	var document struct {
		Command []json.RawMessage `json:"command"`
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&document); err != nil {
		return err
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return fmt.Errorf("worker must contain exactly one JSON object")
	}
	command := make([]string, len(document.Command))
	for index, argument := range document.Command {
		encoded := bytes.TrimSpace(argument)
		if len(encoded) == 0 || encoded[0] != '"' {
			return fmt.Errorf("worker.command[%d] must be a JSON string", index)
		}
		if err := json.Unmarshal(encoded, &command[index]); err != nil {
			return fmt.Errorf("worker.command[%d]: %w", index, err)
		}
	}
	w.Command = command
	return nil
}

var manifestNamePattern = regexp.MustCompile("^[a-z][a-z0-9-]*$")

/*
ParseManifest strictly decodes and checks manifest structure without executing
resources. Host compatibility is checked separately by Manifest.Validate so an
incompatible selection can retain its identity for diagnostics.
*/
func ParseManifest(data []byte) (Manifest, error) {
	var manifest Manifest
	if len(data) > MaxManifestBytes {
		return manifest, fmt.Errorf("manifest exceeds %d bytes", MaxManifestBytes)
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&manifest); err != nil {
		return manifest, fmt.Errorf("manifest JSON: %w", err)
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return manifest, fmt.Errorf("manifest must contain exactly one JSON object")
	}
	if err := manifest.validateStructure(); err != nil {
		return manifest, err
	}
	return manifest, nil
}

/*
Validate checks declarations and host compatibility. An empty hostVersion uses
agent.APIVersion; package release identity never substitutes for that version.
*/
func (m Manifest) Validate(hostVersion string) error {
	if err := m.validateStructure(); err != nil {
		return err
	}
	if hostVersion == "" {
		hostVersion = agent.APIVersion
	}
	host, err := parseReleaseVersion(hostVersion)
	if err != nil {
		return fmt.Errorf("host interface: %w", err)
	}
	minimum, maximum, err := m.HostAPI.bounds()
	if err != nil {
		return err
	}
	if compareRelease(host, minimum) < 0 || compareRelease(host, maximum) >= 0 {
		return fmt.Errorf("package %q requires host API [%s, %s), current %s", m.Name, m.HostAPI.MinInclusive, m.HostAPI.MaxExclusive, hostVersion)
	}
	return nil
}

/*
EntryID returns the public identity of a validated package entry.
*/
func EntryID(packageName, entryName string) string {
	return packageName + ":" + entryName
}

/*
ToolExecutionName returns the provider-safe execution name of a validated tool.
*/
func ToolExecutionName(packageName, toolName string) string {
	return "fxp_" + packageName + "__" + toolName
}

/*
validateStructure checks declarations independently of host/source selection.
*/
func (m Manifest) validateStructure() error {
	if m.ManifestVersion != 1 {
		return fmt.Errorf("manifestVersion must be 1")
	}
	if err := validateName(m.Name, 24); err != nil {
		return fmt.Errorf("name: %w", err)
	}
	if m.Name == "vulpine" || m.Name == "core" {
		return fmt.Errorf("name %q is reserved for the host", m.Name)
	}
	if _, err := parseReleaseVersion(m.Version); err != nil {
		return fmt.Errorf("version: %w", err)
	}
	if _, _, err := m.HostAPI.bounds(); err != nil {
		return err
	}
	if len(m.Skills)+len(m.Entries)+len(m.Tools) == 0 {
		return fmt.Errorf("manifest must declare skills, entries or tools")
	}
	skillRoots := make([]string, 0, len(m.Skills))
	for index, directory := range m.Skills {
		cleaned, err := cleanResourcePath(directory)
		if err != nil {
			return fmt.Errorf("skills[%d]: %w", index, err)
		}
		skillRoots = append(skillRoots, cleaned)
	}
	entryNames := make(map[string]bool)
	needsWorker := len(m.Tools) != 0
	for index, entry := range m.Entries {
		if err := validateName(entry.Name, 32); err != nil {
			return fmt.Errorf("entries[%d].name: %w", index, err)
		}
		if entryNames[entry.Name] {
			return fmt.Errorf("duplicate entry %q", entry.Name)
		}
		entryNames[entry.Name] = true
		switch entry.Kind {
		case "skill":
			resource, err := cleanResourcePath(entry.Path)
			if err != nil {
				return fmt.Errorf("entry %q path: %w", entry.Name, err)
			}
			if path.Base(resource) != "SKILL.md" || !insideSkillRoot(resource, skillRoots) {
				return fmt.Errorf("entry %q must refer to a declared skill SKILL.md", entry.Name)
			}
			if len(entry.ArgumentsSchema) != 0 {
				return fmt.Errorf("skill entry %q uses string-array arguments, not argumentsSchema", entry.Name)
			}
		case "worker":
			needsWorker = true
			if entry.Path != "" {
				return fmt.Errorf("worker entry %q cannot declare a skill path", entry.Name)
			}
			if err := validateSchemaDocument(entry.ArgumentsSchema, true); err != nil {
				return fmt.Errorf("entry %q argumentsSchema: %w", entry.Name, err)
			}
		default:
			return fmt.Errorf("entry %q has unsupported kind %q", entry.Name, entry.Kind)
		}
		if entry.Instructions != "" {
			if _, err := cleanResourcePath(entry.Instructions); err != nil {
				return fmt.Errorf("entry %q instructions: %w", entry.Name, err)
			}
		}
		if err := validateEntryOptions(entry.Options); err != nil {
			return fmt.Errorf("entry %q options: %w", entry.Name, err)
		}
	}
	toolNames := make(map[string]bool)
	for index, tool := range m.Tools {
		if err := validateName(tool.Name, 32); err != nil {
			return fmt.Errorf("tools[%d].name: %w", index, err)
		}
		if toolNames[tool.Name] {
			return fmt.Errorf("duplicate tool %q", tool.Name)
		}
		toolNames[tool.Name] = true
		if err := validateSchemaDocument(tool.InputSchema, false); err != nil {
			return fmt.Errorf("tool %q inputSchema: %w", tool.Name, err)
		}
	}
	if needsWorker && m.Worker == nil {
		return fmt.Errorf("worker entries and tools require a worker command")
	}
	if m.Worker != nil {
		if len(m.Worker.Command) == 0 || strings.TrimSpace(m.Worker.Command[0]) == "" {
			return fmt.Errorf("worker.command requires a nonempty executable")
		}
		for _, argument := range m.Worker.Command {
			if strings.ContainsRune(argument, 0) {
				return fmt.Errorf("worker.command cannot contain NUL")
			}
		}
		if executableResource(m.Worker.Command[0]) {
			if _, err := cleanResourcePath(m.Worker.Command[0]); err != nil {
				return fmt.Errorf("worker.command executable: %w", err)
			}
		}
	}
	return nil
}

/*
validateName enforces the ASCII identity shared by package, entry and tool names.
*/
func validateName(name string, maximum int) error {
	if len(name) > maximum || !manifestNamePattern.MatchString(name) {
		return fmt.Errorf("must start with a lowercase ASCII letter, contain only lowercase letters, digits or hyphens, and have at most %d characters", maximum)
	}
	return nil
}

/*
cleanResourcePath normalizes a portable relative path before opened-root access.
*/
func cleanResourcePath(value string) (string, error) {
	if value == "" || strings.ContainsRune(value, 0) || strings.Contains(value, "\\") {
		return "", fmt.Errorf("resource path must be nonempty and use relative slash-separated components")
	}
	cleaned := path.Clean(value)
	if path.IsAbs(cleaned) || !filepath.IsLocal(filepath.FromSlash(cleaned)) {
		return "", fmt.Errorf("resource path must remain within the package root")
	}
	return cleaned, nil
}

/*
insideSkillRoot compares whole normalized path components rather than prefixes.
*/
func insideSkillRoot(resource string, roots []string) bool {
	for _, root := range roots {
		if root == "." || strings.HasPrefix(resource, root+"/") {
			return true
		}
	}
	return false
}

/*
validateSchemaDocument compiles declarations before they become eligible for
installation/loading. Execution callers retain CompiledSchema for repeated
argument checks; the manifest's raw declaration remains unchanged.
*/
func validateSchemaDocument(raw json.RawMessage, requireObject bool) error {
	schema, err := CompileSchema(raw)
	if err != nil {
		return err
	}
	if requireObject && !schema.allowsObject {
		return fmt.Errorf("worker arguments must admit a JSON object")
	}
	return nil
}

/*
validateEntryOptions rejects impossible static bounds without assuming a profile
or resolving configured model/tool identities before host composition.
*/
func validateEntryOptions(options *agent.RunOptions) error {
	if options == nil {
		return nil
	}
	if options.MaxTurns != nil && *options.MaxTurns <= 0 {
		return fmt.Errorf("maxTurns must be positive when present")
	}
	if options.Timeout != nil && *options.Timeout <= 0 {
		return fmt.Errorf("timeout must be positive when present")
	}
	for _, tool := range options.AllowedTools {
		if strings.TrimSpace(tool) == "" {
			return fmt.Errorf("allowedTools cannot contain an empty tool name")
		}
	}
	return nil
}
