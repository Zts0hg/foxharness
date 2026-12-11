package packageconfig

import (
	"fmt"
	"slices"
	"strings"
)

const draft202012 = "https://json-schema.org/draft/2020-12/schema"

var supportedVocabularies = map[string]bool{
	"https://json-schema.org/draft/2020-12/vocab/core":              true,
	"https://json-schema.org/draft/2020-12/vocab/applicator":        true,
	"https://json-schema.org/draft/2020-12/vocab/unevaluated":       true,
	"https://json-schema.org/draft/2020-12/vocab/validation":        true,
	"https://json-schema.org/draft/2020-12/vocab/meta-data":         true,
	"https://json-schema.org/draft/2020-12/vocab/format-annotation": true,
	"https://json-schema.org/draft/2020-12/vocab/content":           true,
}

/*
checkSchemaPolicy visits only actual schema positions, never annotation/example
values. The meta-schema already checks standard keyword shapes. The pinned
resolver additionally treats legacy additionalItems as a schema, so that position
receives the same dialect policy. Private normalization supplies the implicit
2020-12 dialect only when needed by the library's vocabulary guard; caller bytes
and all instance/default data remain unchanged.
*/
func checkSchemaPolicy(value any, location string) error {
	if _, ok := value.(bool); ok {
		return nil
	}
	document, ok := value.(map[string]any)
	if !ok {
		return fmt.Errorf("schema %s must be an object or boolean", location)
	}
	if declared, present := document["$schema"]; present && declared != draft202012 {
		return fmt.Errorf("schema %s has unsupported $schema %q; require %s", location, declared, draft202012)
	}
	if vocabulary, present := document["$vocabulary"]; present {
		declarations, ok := vocabulary.(map[string]any)
		if !ok {
			return fmt.Errorf("schema %s $vocabulary must be an object", location)
		}
		for _, uri := range sortedSchemaKeys(declarations) {
			required, ok := declarations[uri].(bool)
			if !ok {
				return fmt.Errorf("schema %s vocabulary %q must be boolean", location, uri)
			}
			if required && !supportedVocabularies[uri] {
				return fmt.Errorf("schema %s requires unsupported vocabulary %q", location, uri)
			}
		}
		if _, present := document["$schema"]; !present {
			document["$schema"] = draft202012
		}
	}
	for _, keyword := range []string{"$defs", "definitions", "properties", "patternProperties", "dependentSchemas"} {
		if children, ok := document[keyword].(map[string]any); ok {
			for _, name := range sortedSchemaKeys(children) {
				if err := checkSchemaPolicy(children[name], schemaLocation(location, keyword, name)); err != nil {
					return err
				}
			}
		}
	}
	for _, keyword := range []string{"allOf", "anyOf", "oneOf", "prefixItems"} {
		if children, ok := document[keyword].([]any); ok {
			for index, child := range children {
				if err := checkSchemaPolicy(child, schemaLocation(location, keyword, fmt.Sprint(index))); err != nil {
					return err
				}
			}
		}
	}
	for _, keyword := range []string{"items", "contains", "additionalProperties", "propertyNames", "unevaluatedItems", "unevaluatedProperties", "not", "if", "then", "else", "contentSchema", "additionalItems"} {
		if child, present := document[keyword]; present {
			if err := checkSchemaPolicy(child, schemaLocation(location, keyword)); err != nil {
				return err
			}
		}
	}
	if dependencies, ok := document["dependencies"].(map[string]any); ok {
		for _, name := range sortedSchemaKeys(dependencies) {
			if _, stringsOnly := dependencies[name].([]any); stringsOnly {
				continue
			}
			if err := checkSchemaPolicy(dependencies[name], schemaLocation(location, "dependencies", name)); err != nil {
				return err
			}
		}
	}
	return nil
}

/*
sortedSchemaKeys makes first-error attribution independent of Go map iteration.
*/
func sortedSchemaKeys(document map[string]any) []string {
	keys := make([]string, 0, len(document))
	for key := range document {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	return keys
}

/*
schemaLocation appends escaped JSON Pointer segments to a diagnostic path.
*/
func schemaLocation(base string, segments ...string) string {
	for _, segment := range segments {
		base += "/" + strings.ReplaceAll(strings.ReplaceAll(segment, "~", "~0"), "/", "~1")
	}
	return base
}
