package settings

import (
	"bytes"
	"crypto/subtle"
	"encoding/json"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/Zts0hg/vulpine/internal/llmconfig"
)

/*
validJSONText checks the two cases where encoding/json silently replaces text

	with the Unicode replacement character instead of reporting corrupt input.
*/
func validJSONText(data []byte) bool {
	if !utf8.Valid(data) {
		return false
	}
	for {
		i := bytes.IndexByte(data, '\\')
		if i < 0 {
			return true
		}
		data = data[i+1:]
		if len(data) == 0 {
			return false
		}
		if data[0] != 'u' {
			data = data[1:]
			continue
		}
		if len(data) < 5 {
			return false
		}
		code, err := strconv.ParseUint(string(data[1:5]), 16, 16)
		if err != nil {
			return false
		}
		data = data[5:]
		if code < 0xd800 || code > 0xdfff {
			continue
		}
		if code >= 0xdc00 || len(data) < 6 || data[0] != '\\' || data[1] != 'u' {
			return false
		}
		low, err := strconv.ParseUint(string(data[2:6]), 16, 16)
		if err != nil || low < 0xdc00 || low > 0xdfff {
			return false
		}
		data = data[6:]
	}
}

/*
settingFields names fields consumed by the typed settings reader.

	Unrecognized branches are preserved as raw JSON, including extension nulls.
*/
type settingFields map[string]settingFields

var providerFields = settingFields{
	"chatgpt_account": nil, "image_input": nil, "protocol": nil, "base_url": nil, "model": nil,
	"auth": nil, "api_key_env": nil, "api_key": nil, "api_key_ref": nil,
}

var knownSettings = settingFields{
	"model": nil,
	"llm": {
		"default_provider": nil, "effort": {"*": nil},
		"providers": {"*": providerFields},
	},
	"tui": {
		"theme": nil, "statusline": nil, "permission_mode": nil, "full_access_warning_acknowledged": nil,
		"permissions": {"mode": nil, "full_access_warning_remembered": nil},
	},
}

var credentialFields = settingFields{
	"Format": nil,
	"Keys":   {"*": {"Protocol": nil, "Endpoint": nil, "Key": nil}},
}

/*
	isolatedInvalidModel preserves legacy wizard recovery for a lone numeric

model with an optional default. Check duplicates before decoding the map and
reject any additional fields, including extensions the wizard cannot restore.
*/
func isolatedInvalidModel(raw []byte) bool {
	var legacy struct {
		LLM struct {
			Default   string `json:"default_provider"`
			Providers map[string]struct {
				Model json.Number `json:"model"`
			} `json:"providers"`
		} `json:"llm"`
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	return knownSettings.valid(raw, structFields) && dec.Decode(&legacy) == nil && len(legacy.LLM.Providers) == 1
}

/* fieldMatching describes the decoder used for the current JSON object. */
type fieldMatching int

const (
	structFields fieldMatching = iota
	settingsRoot
	wizardRoot
	mapFields
	mergedLLMFields
	providerMap
)

/* member keeps raw map keys exact and matches struct fields like encoding/json. */
func (fields settingFields) member(name string, matching fieldMatching) (string, settingFields, bool) {
	if child, ok := fields["*"]; ok {
		return name, child, true
	}
	if matching == mapFields {
		child, ok := fields[name]
		return name, child, ok
	}
	for key, child := range fields {
		if strings.EqualFold(name, key) {
			return key, child, true
		}
	}
	return name, nil, false
}

/* llmValues compares scalar choices across legacy aliases by canonical field name and exact map ID. */
type llmValues struct {
	children   map[string]*llmValues
	value      *string
	profile    *llmconfig.Profile
	allowClear bool
}

/* child shares one comparison across all spellings of the same setting. */
func (v *llmValues) child(key string) *llmValues {
	if v.children == nil {
		v.children = make(map[string]*llmValues)
	}
	if v.children[key] == nil {
		v.children[key] = &llmValues{}
	}
	return v.children[key]
}

/* acceptProfile compares whole profiles because Go replaces the value at a repeated map key. */
func (v *llmValues) acceptProfile(dec *json.Decoder) bool {
	var raw json.RawMessage
	var p llmconfig.Profile
	if dec.Decode(&raw) != nil || json.Unmarshal(raw, &p) != nil {
		return false
	}
	profileDecoder := json.NewDecoder(bytes.NewReader(raw))
	if !providerFields.present(profileDecoder, mergedLLMFields, &llmValues{}) {
		return false
	}
	if p.Auth == "" && !p.UsesChatGPT() {
		p.Auth = llmconfig.AuthAPIKey
	}
	if p.ImageInput == "" {
		p.ImageInput = "auto"
	}
	if v.profile != nil {
		return v.profile.Equal(p)
	}
	v.profile = &p
	return true
}

/* present rejects duplicate known members and nulls before typed decoding. */
func (fields settingFields) present(dec *json.Decoder, matching fieldMatching, aliases *llmValues) bool {
	token, err := dec.Token()
	if err != nil || token == nil {
		return false
	}
	switch token {
	case json.Delim('{'):
		seen := make(map[string]bool)
		for dec.More() {
			key, err := dec.Token()
			name, ok := key.(string)
			if err != nil || !ok {
				return false
			}
			id, child, known := fields.member(name, matching)
			if !known {
				var ignored json.RawMessage
				if dec.Decode(&ignored) != nil {
					return false
				}
				continue
			}
			if matching == providerMap {
				if seen[name] || !aliases.child(name).acceptProfile(dec) {
					return false
				}
				seen[name] = true
				continue
			}
			/* Only the direct TUI fields are read into a raw map. Legacy
			permissions inside that map are decoded into a struct again. */
			childMatching := structFields
			var childValues *llmValues
			switch {
			case matching == mergedLLMFields || (matching == settingsRoot && id == "llm"):
				childMatching = mergedLLMFields
				if id == "providers" && child != nil {
					childMatching = providerMap
				}
				childValues = aliases.child(id)
				id = name
			case matching == settingsRoot && id == "tui":
				childMatching = mapFields
			}
			if seen[id] || !child.present(dec, childMatching, childValues) {
				return false
			}
			seen[id] = true
		}
	case json.Delim('['):
		for dec.More() {
			if !fields.present(dec, matching, aliases) {
				return false
			}
		}
	default:
		if matching == mergedLLMFields {
			value, ok := token.(string)
			if !ok {
				return false
			}
			// A repeated scalar can contain an inline API key.
			if aliases.value != nil && !(aliases.allowClear && value == "") {
				if subtle.ConstantTimeCompare([]byte(*aliases.value), []byte(value)) != 1 {
					return false
				}
			}
			aliases.value = &value
		}
		return true
	}
	_, err = dec.Token()
	return err == nil
}

// valid checks every known value. The subsequent typed read validates shape and trailing data.
func (fields settingFields) valid(raw []byte, matching fieldMatching) bool {
	if !validJSONText(raw) {
		return false
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	values := &llmValues{}
	if matching == wizardRoot {
		/* A legacy wizard save may explicitly clear the last default alias. */
		values.child("llm").child("default_provider").allowClear = true
		matching = settingsRoot
	}
	return fields.present(dec, matching, values)
}
