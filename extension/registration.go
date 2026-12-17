package extension

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"sort"
)

var identityName = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)

/*
SchemaDigest hashes deterministically encoded JSON with sorted object keys and
preserved number lexemes. It is an identity convention, not RFC 8785 or schema
validation. The host separately compiles and enforces supported schemas.
*/
func SchemaDigest(raw json.RawMessage) (string, error) {
	if len(raw) == 0 || len(raw) > MaxValueBytes {
		return "", fmt.Errorf("schema size must be between 1 and %d bytes", MaxValueBytes)
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		return "", err
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return "", fmt.Errorf("schema must contain one JSON value")
	}
	switch value.(type) {
	case map[string]any, bool:
	default:
		return "", fmt.Errorf("schema must be an object or boolean")
	}
	encoded, err := json.Marshal(value)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(encoded)
	return hex.EncodeToString(sum[:]), nil
}

/* Descriptor validates executable registrations and derives sorted identities. */
func (r Registration) Descriptor() (Descriptor, error) {
	d := Descriptor{Package: r.Package, Entries: []Identity{}, Tools: []Identity{}}
	if !identityName.MatchString(r.Package) || len(r.Package) > 24 || r.Package == "vulpine" || r.Package == "core" {
		return d, fmt.Errorf("invalid package identity")
	}
	seen := map[string]bool{}
	add := func(name string, schema json.RawMessage, handler bool, identities *[]Identity) error {
		if !identityName.MatchString(name) || len(name) > 32 || seen[name] || !handler {
			return fmt.Errorf("invalid, duplicate or unimplemented registration %q", name)
		}
		seen[name] = true
		digest, err := SchemaDigest(schema)
		if err != nil {
			return fmt.Errorf("registration %q schema: %w", name, err)
		}
		*identities = append(*identities, Identity{Name: name, SchemaDigest: digest})
		return nil
	}
	for _, entry := range r.Entries {
		if err := add(entry.Name, entry.ArgumentsSchema, entry.Run != nil, &d.Entries); err != nil {
			return d, err
		}
	}
	seen = map[string]bool{}
	for _, tool := range r.Tools {
		if err := add(tool.Name, tool.InputSchema, tool.Execute != nil, &d.Tools); err != nil {
			return d, err
		}
	}
	sort.Slice(d.Entries, func(i, j int) bool { return d.Entries[i].Name < d.Entries[j].Name })
	sort.Slice(d.Tools, func(i, j int) bool { return d.Tools[i].Name < d.Tools[j].Name })
	return d, nil
}
