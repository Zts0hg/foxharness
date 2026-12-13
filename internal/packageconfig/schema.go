package packageconfig

import (
	"encoding/json"
	"fmt"

	"github.com/google/jsonschema-go/jsonschema"
)

/*
MaxSchemaBytes bounds an encoded schema, including surrounding whitespace.
*/
const MaxSchemaBytes = 1 << 20

/*
MaxArgumentsBytes bounds encoded invocation/tool arguments before decoding.
*/
const MaxArgumentsBytes = 1 << 20

/*
CompiledSchema is a reusable, immutable argument contract. Validation uses the
pinned library's Draft 2020-12 behavior, Go regular expressions and encoding/json
float64 number representation. It does not promise arbitrary-precision JSON
numbers or format/content assertions, and never applies schema defaults.
*/
type CompiledSchema struct {
	resolved     *jsonschema.Resolved
	allowsObject bool
}

/*
CompileSchema validates raw schema shape, supported dialect/vocabulary and local
references before returning a reusable contract. External loading is disabled.
The raw bytes remain owned by the caller and are never retained or rewritten.
*/
func CompileSchema(raw []byte) (*CompiledSchema, error) {
	if len(raw) > MaxSchemaBytes {
		return nil, fmt.Errorf("schema exceeds %d bytes", MaxSchemaBytes)
	}
	var document any
	if err := json.Unmarshal(raw, &document); err != nil {
		return nil, fmt.Errorf("schema JSON: %w", err)
	}
	meta, err := resolvedDraftMeta()
	if err != nil {
		return nil, fmt.Errorf("initialize offline schema contract: %w", err)
	}
	if err := meta.Validate(document); err != nil {
		return nil, fmt.Errorf("schema shape: %w", err)
	}
	if err := checkSchemaPolicy(document, "#"); err != nil {
		return nil, err
	}
	encoded, err := json.Marshal(document)
	if err != nil {
		return nil, fmt.Errorf("encode private schema: %w", err)
	}
	var schema jsonschema.Schema
	if err := json.Unmarshal(encoded, &schema); err != nil {
		return nil, fmt.Errorf("schema representation: %w", err)
	}
	resolved, err := schema.Resolve(&jsonschema.ResolveOptions{Loader: nil, ValidateDefaults: false})
	if err != nil {
		return nil, fmt.Errorf("schema resolution: %w", err)
	}
	object, err := analyzeSchema(resolved.Schema())
	if err != nil {
		return nil, err
	}
	return &CompiledSchema{resolved: resolved, allowsObject: object}, nil
}

/*
Validate checks one bounded JSON argument value without applying defaults or
rewriting input. The compiled contract supports concurrent calls; each validation
owns its decoded JSON and the library's per-call state. A nil contract is invalid.
*/
func (s *CompiledSchema) Validate(raw []byte) error {
	if s == nil || s.resolved == nil {
		return fmt.Errorf("compiled schema is unavailable")
	}
	if len(raw) > MaxArgumentsBytes {
		return fmt.Errorf("arguments exceed %d bytes", MaxArgumentsBytes)
	}
	var arguments any
	if err := json.Unmarshal(raw, &arguments); err != nil {
		return fmt.Errorf("arguments JSON: %w", err)
	}
	if err := s.resolved.Validate(arguments); err != nil {
		return fmt.Errorf("arguments: %w", err)
	}
	return nil
}
