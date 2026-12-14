package packageconfig

import (
	"embed"
	"encoding/json"
	"fmt"
	"net/url"
	"sync"

	"github.com/google/jsonschema-go/jsonschema"
)

//go:embed metaschema/draft2020-12/schema.json metaschema/draft2020-12/meta/*.json
var offlineMetaAssets embed.FS

var offlineMetaFiles = map[string]string{
	draft202012: "metaschema/draft2020-12/schema.json",
	"https://json-schema.org/draft/2020-12/meta/core":              "metaschema/draft2020-12/meta/core.json",
	"https://json-schema.org/draft/2020-12/meta/applicator":        "metaschema/draft2020-12/meta/applicator.json",
	"https://json-schema.org/draft/2020-12/meta/unevaluated":       "metaschema/draft2020-12/meta/unevaluated.json",
	"https://json-schema.org/draft/2020-12/meta/validation":        "metaschema/draft2020-12/meta/validation.json",
	"https://json-schema.org/draft/2020-12/meta/meta-data":         "metaschema/draft2020-12/meta/meta-data.json",
	"https://json-schema.org/draft/2020-12/meta/format-annotation": "metaschema/draft2020-12/meta/format-annotation.json",
	"https://json-schema.org/draft/2020-12/meta/content":           "metaschema/draft2020-12/meta/content.json",
}

var resolvedDraftMeta = sync.OnceValues(compileOfflineMeta)

/*
compileOfflineMeta initializes only trusted embedded schemas. The loader is never
passed to user schema compilation; even a user reference to one of these exact
URIs remains external and is rejected by the independent resolver.
*/
func compileOfflineMeta() (*jsonschema.Resolved, error) {
	uri, err := url.Parse(draft202012)
	if err != nil {
		return nil, err
	}
	schema, err := loadOfflineMeta(uri)
	if err != nil {
		return nil, err
	}
	return schema.Resolve(&jsonschema.ResolveOptions{Loader: loadOfflineMeta, ValidateDefaults: false})
}

/*
loadOfflineMeta accepts exact immutable meta-schema identities without filesystem
path derivation, HTTP, file access or fallback loading. Each load decodes a fresh
schema for the pinned resolver's private initialization state.
*/
func loadOfflineMeta(uri *url.URL) (*jsonschema.Schema, error) {
	if uri == nil {
		return nil, fmt.Errorf("missing offline meta-schema URI")
	}
	filename, ok := offlineMetaFiles[uri.String()]
	if !ok {
		return nil, fmt.Errorf("unknown offline meta-schema URI %q", uri)
	}
	data, err := offlineMetaAssets.ReadFile(filename)
	if err != nil {
		return nil, err
	}
	var schema jsonschema.Schema
	if err := json.Unmarshal(data, &schema); err != nil {
		return nil, fmt.Errorf("decode offline meta-schema %q: %w", uri, err)
	}
	return &schema, nil
}
