package settings

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/Zts0hg/foxharness/internal/effort"
	"github.com/Zts0hg/foxharness/internal/llmconfig"
	"github.com/Zts0hg/foxharness/internal/privatefile"
)

// Settings holds the user preferences read from ~/.foxharness/settings.json.
// The raw field preserves the original JSON bytes so that Save can rewrite the
// file without dropping unknown fields added by future versions.
type Settings struct {
	Model string
	LLM   llmconfig.Settings
	TUI   TUISettings

	raw             json.RawMessage
	invalidSnapshot bool // Rejected input participates only in the conflict check.
}

// TUISettings contains persisted terminal UI preferences.
type TUISettings struct {
	Theme       string             `json:"theme,omitempty"`
	Statusline  []string           `json:"statusline,omitempty"`
	Permissions PermissionSettings `json:"-"`
}

// PermissionSettings contains persisted TUI permission-mode preferences.
type PermissionSettings struct {
	Mode                        string
	FullAccessWarningRemembered bool
}

// Load reads ~/.foxharness/settings.json. If the file is missing, malformed,
// or unreadable, it returns a zero-value Settings without error so callers can
// fall back to defaults transparently.
func Load(homeDir string) (*Settings, error) {
	path := filepath.Join(homeDir, ".foxharness", "settings.json")
	data, err := privatefile.ReadFile(path)
	if err != nil {
		return &Settings{}, nil
	}

	raw := json.RawMessage(data)
	var parsed struct {
		Model string             `json:"model"`
		LLM   llmconfig.Settings `json:"llm"`
		TUI   json.RawMessage    `json:"tui"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		log.Printf("[Settings] failed to parse %s: %v", path, err)
		// Preserve only the observed bytes for conflict detection. Typed values stay empty.
		return &Settings{raw: raw, invalidSnapshot: true}, nil
	}

	return &Settings{Model: parsed.Model, LLM: parsed.LLM, TUI: parseTUISettings(path, parsed.TUI), raw: raw}, nil
}

func parseTUISettings(path string, raw json.RawMessage) TUISettings {
	if len(raw) == 0 || string(raw) == "null" {
		return TUISettings{}
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		log.Printf("[Settings] failed to parse tui settings in %s: %v", path, err)
		return TUISettings{}
	}

	var tui TUISettings
	if rawTheme, ok := fields["theme"]; ok {
		if err := json.Unmarshal(rawTheme, &tui.Theme); err != nil {
			log.Printf("[Settings] ignored invalid tui.theme in %s: %v", path, err)
			tui.Theme = ""
		}
	}
	if rawStatusline, ok := fields["statusline"]; ok {
		items, err := parseTUIStatusline(rawStatusline)
		if err != nil {
			log.Printf("[Settings] ignored invalid tui.statusline in %s: %v", path, err)
		} else {
			tui.Statusline = items
		}
	}
	if rawMode, ok := fields["permission_mode"]; ok {
		if err := json.Unmarshal(rawMode, &tui.Permissions.Mode); err != nil {
			log.Printf("[Settings] ignored invalid tui.permission_mode in %s: %v", path, err)
			tui.Permissions.Mode = ""
		}
	}
	_, hasFullAccessWarningAcknowledged := fields["full_access_warning_acknowledged"]
	if rawAck, ok := fields["full_access_warning_acknowledged"]; ok {
		if err := json.Unmarshal(rawAck, &tui.Permissions.FullAccessWarningRemembered); err != nil {
			log.Printf("[Settings] ignored invalid tui.full_access_warning_acknowledged in %s: %v", path, err)
			tui.Permissions.FullAccessWarningRemembered = false
		}
	}
	if rawPermissions, ok := fields["permissions"]; ok {
		var permissions PermissionSettings
		if err := parseLegacyPermissions(rawPermissions, &permissions); err != nil {
			log.Printf("[Settings] ignored invalid tui.permissions in %s: %v", path, err)
		} else {
			if tui.Permissions.Mode == "" {
				tui.Permissions.Mode = permissions.Mode
			}
			if !hasFullAccessWarningAcknowledged {
				tui.Permissions.FullAccessWarningRemembered = permissions.FullAccessWarningRemembered
			}
		}
	}
	return tui
}

func parseLegacyPermissions(raw json.RawMessage, out *PermissionSettings) error {
	var legacy struct {
		Mode                        string `json:"mode"`
		FullAccessWarningRemembered bool   `json:"full_access_warning_remembered"`
	}
	if err := json.Unmarshal(raw, &legacy); err != nil {
		return err
	}
	out.Mode = legacy.Mode
	out.FullAccessWarningRemembered = legacy.FullAccessWarningRemembered
	return nil
}

func parseTUIStatusline(raw json.RawMessage) ([]string, error) {
	var items []string
	if err := json.Unmarshal(raw, &items); err == nil {
		return items, nil
	}

	var text string
	if err := json.Unmarshal(raw, &text); err != nil {
		return nil, err
	}
	parts := strings.FieldsFunc(text, func(r rune) bool {
		return r == ',' || r == ' ' || r == '\t' || r == '\n' || r == '\r'
	})
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			out = append(out, part)
		}
	}
	return out, nil
}

// Save writes Settings to ~/.foxharness/settings.json atomically. It creates
// the .foxharness directory if needed and preserves any unknown fields already
// present in the file. The output file has 0600 permissions.
func Save(homeDir string, s *Settings) error {
	dir := filepath.Join(homeDir, ".foxharness")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("create settings directory: %w", err)
	}

	// Keep snapshot comparison and replacement in the same cross-process
	// critical section. A picker may have been open for an arbitrary time.
	lock, err := lockSettings(dir)
	if err != nil {
		return fmt.Errorf("settings busy or unavailable, reload and retry: %w", err)
	}
	defer lock.Close()
	dst := filepath.Join(dir, "settings.json")
	current, err := privatefile.ReadFile(dst)
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("check current settings: %w", err)
	}
	if !bytes.Equal(current, s.raw) {
		return fmt.Errorf("settings changed since loading, reload and retry")
	}
	merged := mergeRaw(s)

	tmp, err := os.CreateTemp(dir, ".settings-*.tmp")
	if err != nil {
		return fmt.Errorf("create temp file: %w", err)
	}
	tmpPath := tmp.Name()

	if _, err := tmp.Write(merged); err != nil {
		tmp.Close()
		os.Remove(tmpPath)
		return fmt.Errorf("write temp file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpPath)
		return fmt.Errorf("close temp file: %w", err)
	}

	if err := os.Rename(tmpPath, dst); err != nil {
		os.Remove(tmpPath)
		return fmt.Errorf("rename temp file: %w", err)
	}
	if err := os.Chmod(dst, 0600); err != nil {
		return fmt.Errorf("chmod settings file: %w", err)
	}
	s.raw = merged
	s.invalidSnapshot = false
	return nil
}

// SetProviderModel updates the model for an existing LLM provider profile.
func SetProviderModel(s *Settings, providerID string, model string) error {
	if s == nil {
		return fmt.Errorf("settings cannot be nil")
	}
	providerID = strings.TrimSpace(providerID)
	model = strings.TrimSpace(model)
	if providerID == "" {
		return fmt.Errorf("provider id cannot be empty")
	}
	if model == "" {
		return fmt.Errorf("model cannot be empty")
	}
	if s.LLM.Providers == nil {
		return fmt.Errorf("provider profile %q not found", providerID)
	}
	profile, ok := s.LLM.Providers[providerID]
	if !ok {
		return fmt.Errorf("provider profile %q not found", providerID)
	}
	profile.Model = model
	s.LLM.Providers[providerID] = profile
	return nil
}

// SetProvider upserts a provider profile under llm.providers, creating the map
// when none exists. It is the persistence entry point used by the `fox config`
// add flow.
func SetProvider(s *Settings, id string, profile llmconfig.Profile) error {
	if s == nil {
		return fmt.Errorf("settings cannot be nil")
	}
	id = strings.TrimSpace(id)
	if id == "" {
		return fmt.Errorf("provider id cannot be empty")
	}
	if s.LLM.Providers == nil {
		s.LLM.Providers = map[string]llmconfig.Profile{}
	}
	s.LLM.Providers[id] = profile
	return nil
}

// SetDefaultProvider sets llm.default_provider after verifying that a profile
// with the given id exists, mirroring SetProviderModel's existence check.
func SetDefaultProvider(s *Settings, id string) error {
	if s == nil {
		return fmt.Errorf("settings cannot be nil")
	}
	id = strings.TrimSpace(id)
	if id == "" {
		return fmt.Errorf("provider id cannot be empty")
	}
	if s.LLM.Providers == nil {
		return fmt.Errorf("provider profile %q not found", id)
	}
	if _, ok := s.LLM.Providers[id]; !ok {
		return fmt.Errorf("provider profile %q not found", id)
	}
	s.LLM.DefaultProvider = id
	return nil
}

// SetEffort stores or clears the persisted effort value for a provider
// protocol. Passing effort.Auto clears the explicit value.
func SetEffort(s *Settings, protocol string, value string) error {
	if s == nil {
		return fmt.Errorf("settings cannot be nil")
	}
	protocol = strings.ToLower(strings.TrimSpace(protocol))
	value, err := effort.Validate(protocol, value)
	if err != nil {
		return err
	}
	if value == effort.Auto {
		delete(s.LLM.Effort, protocol)
		return nil
	}
	if s.LLM.Effort == nil {
		s.LLM.Effort = map[string]string{}
	}
	s.LLM.Effort[protocol] = value
	return nil
}

// mergeRaw builds the final JSON bytes. If raw bytes from a previous load
// exist, it patches known LLM fields while preserving unknown fields and
// legacy top-level fields. Otherwise it marshals the new settings schema from
// scratch.
func mergeRaw(s *Settings) []byte {
	if s.raw != nil && !s.invalidSnapshot {
		var m map[string]json.RawMessage
		if err := json.Unmarshal(s.raw, &m); err == nil && m != nil {
			if hasLLMSettings(s.LLM) || hasSavedEffort(m) {
				updateFields(m, "llm", func(raw json.RawMessage) json.RawMessage { return mergeLLMRaw(raw, s.LLM) })
			}
			if hasTUISettings(s.TUI) {
				m["tui"] = mergeTUIRaw(m["tui"], s.TUI)
			}
			out, err := json.MarshalIndent(m, "", "  ")
			if err == nil {
				return append(out, '\n')
			}
		}
	}

	m := map[string]any{}
	if hasLLMSettings(s.LLM) {
		m["llm"] = s.LLM
	}
	if hasTUISettings(s.TUI) {
		m["tui"] = mergeTUIRaw(nil, s.TUI)
	}
	out, _ := json.MarshalIndent(m, "", "  ")
	return append(out, '\n')
}

func hasLLMSettings(llm llmconfig.Settings) bool {
	return llm.DefaultProvider != "" || len(llm.Providers) > 0 || len(llm.Effort) > 0
}

/* hasSavedEffort recognizes aliases when the final explicit effort is cleared. */
func hasSavedEffort(settings map[string]json.RawMessage) bool {
	for key, raw := range settings {
		if strings.EqualFold(key, "llm") && rawLLMHasField(raw, "effort") {
			return true
		}
	}
	return false
}

func rawLLMHasField(raw json.RawMessage, field string) bool {
	var m map[string]json.RawMessage
	if len(raw) == 0 || json.Unmarshal(raw, &m) != nil {
		return false
	}
	for key := range m {
		if strings.EqualFold(key, field) {
			return true
		}
	}
	return false
}

func hasTUISettings(tui TUISettings) bool {
	return tui.Theme != "" || len(tui.Statusline) > 0 || hasPermissionSettings(tui.Permissions)
}

func hasPermissionSettings(p PermissionSettings) bool {
	return p.Mode != "" || p.FullAccessWarningRemembered
}

/* updateFields patches every spelling the decoder accepts, keeping branch-local extension fields even in documents saved by older versions with duplicate aliases. */
func updateFields(m map[string]json.RawMessage, name string, update func(json.RawMessage) json.RawMessage) {
	found := false
	for k, raw := range m {
		if strings.EqualFold(k, name) {
			m[k] = update(raw)
			found = true
		}
	}
	if !found {
		m[name] = update(nil)
	}
}

func mergeLLMRaw(raw json.RawMessage, llm llmconfig.Settings) json.RawMessage {
	var m map[string]json.RawMessage
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &m)
	}
	if m == nil {
		m = make(map[string]json.RawMessage)
	}
	if llm.DefaultProvider != "" || rawLLMHasField(raw, "default_provider") {
		defaultProviderJSON, _ := json.Marshal(llm.DefaultProvider)
		updateFields(m, "default_provider", func(json.RawMessage) json.RawMessage { return defaultProviderJSON })
	}
	if len(llm.Providers) > 0 {
		updateFields(m, "providers", func(old json.RawMessage) json.RawMessage { return mergeProvidersRaw(old, llm.Providers) })
	}
	if len(llm.Effort) > 0 || rawLLMHasField(raw, "effort") {
		updateFields(m, "effort", func(old json.RawMessage) json.RawMessage { return mergeEffortRaw(old, llm.Effort) })
	}
	out, _ := json.Marshal(m)
	return out
}

func mergeEffortRaw(raw json.RawMessage, efforts map[string]string) json.RawMessage {
	var m map[string]json.RawMessage
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &m)
	}
	if m == nil {
		m = make(map[string]json.RawMessage)
	}
	for protocol, value := range efforts {
		data, _ := json.Marshal(value)
		m[protocol] = data
	}
	for protocol := range m {
		if _, ok := efforts[protocol]; !ok {
			delete(m, protocol)
		}
	}
	out, _ := json.Marshal(m)
	return out
}

func mergeTUIRaw(raw json.RawMessage, tui TUISettings) json.RawMessage {
	var m map[string]json.RawMessage
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &m)
	}
	if m == nil {
		m = make(map[string]json.RawMessage)
	}
	setStringField(m, "theme", tui.Theme)
	if len(tui.Statusline) > 0 {
		statuslineJSON, _ := json.Marshal(tui.Statusline)
		m["statusline"] = statuslineJSON
	}
	if hasPermissionSettings(tui.Permissions) {
		setStringField(m, "permission_mode", tui.Permissions.Mode)
		if tui.Permissions.FullAccessWarningRemembered || fieldExists(raw, "full_access_warning_acknowledged") {
			data, _ := json.Marshal(tui.Permissions.FullAccessWarningRemembered)
			m["full_access_warning_acknowledged"] = data
		}
	}
	out, _ := json.Marshal(m)
	return out
}

func fieldExists(raw json.RawMessage, name string) bool {
	var m map[string]json.RawMessage
	if len(raw) == 0 || json.Unmarshal(raw, &m) != nil {
		return false
	}
	_, ok := m[name]
	return ok
}

func mergeProvidersRaw(raw json.RawMessage, providers map[string]llmconfig.Profile) json.RawMessage {
	var m map[string]json.RawMessage
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &m)
	}
	if m == nil {
		m = make(map[string]json.RawMessage)
	}
	for id, profile := range providers {
		m[id] = mergeProviderRaw(m[id], profile)
	}
	out, _ := json.Marshal(m)
	return out
}

func mergeProviderRaw(raw json.RawMessage, profile llmconfig.Profile) json.RawMessage {
	var m map[string]json.RawMessage
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &m)
	}
	if m == nil {
		m = make(map[string]json.RawMessage)
	}
	// Profile is a complete typed snapshot. Retire every known alias, including
	// empty values removed during replacement. Unknown fields remain branch-local.
	for key := range m {
		for _, field := range []string{"protocol", "image_input", "base_url", "model", "auth", "chatgpt_account", "api_key_env", "api_key"} {
			if strings.EqualFold(key, field) {
				delete(m, key)
				break
			}
		}
	}
	setStringField(m, "protocol", profile.Protocol)
	setStringField(m, "image_input", profile.ImageInput)
	setStringField(m, "base_url", profile.BaseURL)
	setStringField(m, "model", profile.Model)
	setStringField(m, "auth", profile.Auth)
	setStringField(m, "chatgpt_account", profile.ChatGPTAccount)
	setStringField(m, "api_key_env", profile.APIKeyEnv)
	setStringField(m, "api_key", profile.APIKey)
	out, _ := json.Marshal(m)
	return out
}

func setStringField(m map[string]json.RawMessage, name string, value string) {
	if value == "" {
		return
	}
	data, _ := json.Marshal(value)
	m[name] = data
}
