package packageconfig

import (
	"encoding/json"
	"fmt"
	"net/url"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/Zts0hg/vulpine/agent"
)

/* MaxRecordBytes bounds one scope's selection document. */
const MaxRecordBytes = 4 << 20

/* Record selects immutable managed content without owning its original source. */
type Record struct {
	/* Name is the canonical package identity. */
	Name string `json:"name"`
	/* Version is the selected manifest release version. */
	Version string `json:"version"`
	/* Generation is the immutable content's lowercase SHA-256 digest. */
	Generation string `json:"generation"`
	/* Source records provenance without granting ownership of the original. */
	Source agent.PackageSource `json:"source"`
}

/* recordDocument keeps unknown metadata through focused mutations. */
type recordDocument struct {
	fields   map[string]json.RawMessage
	packages map[string]json.RawMessage
}

var generationPattern = regexp.MustCompile(`^[a-f0-9]{64}$`)
var commitPattern = regexp.MustCompile(`^[a-f0-9]{40}([a-f0-9]{24})?$`)

/* Validate checks the identity and source fields used by managed storage. */
func (r Record) Validate() error {
	if err := validateName(r.Name, 24); err != nil {
		return fmt.Errorf("package name: %w", err)
	}
	if r.Name == "vulpine" || r.Name == "core" {
		return fmt.Errorf("reserved package name %q", r.Name)
	}
	if _, err := parseReleaseVersion(r.Version); err != nil {
		return err
	}
	if !generationPattern.MatchString(r.Generation) {
		return fmt.Errorf("generation must be a lowercase SHA-256 digest")
	}
	switch r.Source.Kind {
	case agent.SourceLocal:
		if !filepath.IsAbs(r.Source.Path) || r.Source.URL != "" || r.Source.RequestedRevision != "" || r.Source.ResolvedRevision != "" {
			return fmt.Errorf("local source requires an absolute path without Git fields")
		}
	case agent.SourceGit:
		if r.Source.URL == "" || r.Source.Path != "" || r.Source.RequestedRevision == "" || !commitPattern.MatchString(r.Source.ResolvedRevision) {
			return fmt.Errorf("Git source requires a URL and requested/resolved fixed revision")
		}
		if err := ValidateGitAddress(r.Source.URL); err != nil {
			return err
		}
	default:
		return fmt.Errorf("unsupported source kind %q", r.Source.Kind)
	}
	return nil
}

/* decodeRecord retains the map key as authority even for invalid shadow records. */
func decodeRecord(name string, raw json.RawMessage) (Record, error) {
	var record Record
	if err := json.Unmarshal(raw, &record); err != nil {
		return Record{Name: name}, fmt.Errorf("package %q record: %w", name, err)
	}
	if record.Name != name {
		return Record{Name: name}, fmt.Errorf("package %q record identity mismatch", name)
	}
	if err := record.Validate(); err != nil {
		record.Source = agent.PackageSource{}
		return record, err
	}
	return record, nil
}

/* IsLocalGitPath follows Git's rule for disambiguating local paths and SCP addresses. */
func IsLocalGitPath(address string) bool {
	prefix, _, colon := strings.Cut(address, ":")
	return !colon || strings.Contains(prefix, "/") || filepath.IsAbs(address)
}

/* ValidateGitAddress rejects embedded secrets and executable remote helpers. */
func ValidateGitAddress(address string) error {
	/* Only a leading <transport>:: selects a remote helper. A preceding slash,
	colon or opening bracket puts :: in a path, URL or IPv6 host instead. */
	prefix, _, doubleColon := strings.Cut(address, "::")
	if strings.ContainsAny(address, "\x00\r\n") || doubleColon && !strings.ContainsAny(prefix, "/:[") {
		return fmt.Errorf("unsupported Git address; use a local path or standard Git transport")
	}
	if !strings.Contains(address, "://") {
		return nil
	}
	u, err := url.Parse(address)
	if err != nil {
		return fmt.Errorf("invalid Git address")
	}
	if u.RawQuery != "" || u.Fragment != "" {
		return fmt.Errorf("Git address must not contain query or fragment credentials")
	}
	switch u.Scheme {
	case "https", "http", "git", "file":
		if u.User != nil {
			return fmt.Errorf("Git address must not contain embedded credentials")
		}
	case "ssh":
		if u.User != nil {
			if _, present := u.User.Password(); present {
				return fmt.Errorf("Git address must not contain a password")
			}
		}
	default:
		return fmt.Errorf("unsupported Git transport")
	}
	return nil
}

/* decodeRecordDocument rejects unreadable authority without inventing fallback. */
func decodeRecordDocument(raw []byte) (recordDocument, error) {
	doc := recordDocument{fields: map[string]json.RawMessage{}, packages: map[string]json.RawMessage{}}
	if raw == nil {
		doc.fields["formatVersion"] = json.RawMessage("1")
		return doc, nil
	}
	if len(raw) > MaxRecordBytes {
		return doc, fmt.Errorf("selection document exceeds %d bytes", MaxRecordBytes)
	}
	if err := json.Unmarshal(raw, &doc.fields); err != nil || doc.fields == nil {
		return doc, fmt.Errorf("selection document must be a JSON object")
	}
	var version int
	if err := json.Unmarshal(doc.fields["formatVersion"], &version); err != nil || version != 1 {
		return doc, fmt.Errorf("selection formatVersion must be 1")
	}
	if err := json.Unmarshal(doc.fields["packages"], &doc.packages); err != nil || doc.packages == nil {
		return doc, fmt.Errorf("selection packages must be an object")
	}
	return doc, nil
}

/* mergeRecord replaces known selection fields while preserving unknown metadata. */
func mergeRecord(old json.RawMessage, record Record) (json.RawMessage, error) {
	fields := map[string]json.RawMessage{}
	if len(old) > 0 {
		if err := json.Unmarshal(old, &fields); err != nil || fields == nil {
			return nil, fmt.Errorf("existing record metadata is not an object")
		}
	}
	encoded, err := json.Marshal(record)
	if err != nil {
		return nil, err
	}
	var known map[string]json.RawMessage
	if err := json.Unmarshal(encoded, &known); err != nil {
		return nil, err
	}
	source := map[string]json.RawMessage{}
	if raw := fields["source"]; len(raw) > 0 {
		if err := json.Unmarshal(raw, &source); err != nil || source == nil {
			return nil, fmt.Errorf("existing source metadata is not an object")
		}
	}
	for _, key := range []string{"kind", "path", "url", "requestedRevision", "resolvedRevision"} {
		delete(source, key)
	}
	var newSource map[string]json.RawMessage
	if err := json.Unmarshal(known["source"], &newSource); err != nil {
		return nil, err
	}
	for k, v := range newSource {
		source[k] = v
	}
	known["source"], err = json.Marshal(source)
	if err != nil {
		return nil, err
	}
	for k, v := range known {
		fields[k] = v
	}
	return json.Marshal(fields)
}
