package packageconfig

import (
	"fmt"
	"maps"
	"net/url"
	"reflect"
	"slices"
	"strings"

	"github.com/google/jsonschema-go/jsonschema"
)

/*
schemaGraph indexes the typed declarations the pinned validator actually
executes. Its resolver validates references but does not expose their targets
or guard against evaluating the same schema on the same instance forever.
*/
type schemaGraph struct {
	paths     map[string]*schemaNode
	resources map[string]*schemaResource
	dynamic   map[string]*schemaNode
	nodes     []*schemaNode
}

/* schemaResource is a local base URI and its own anchor namespace. */
type schemaResource struct {
	base    *url.URL
	path    string
	anchors map[string]*schemaNode
}

/* schemaNode records only edges that can reuse the current instance during validation. */
type schemaNode struct {
	schema                    *jsonschema.Schema
	resource                  *schemaResource
	path                      string
	all, anyOf, oneOf, checks []*schemaNode
	visiting, done, object    bool
}

/* analyzeSchema checks all schema positions, including independently referenced embedded resources. */
func analyzeSchema(root *jsonschema.Schema) (bool, error) {
	base := &schemaResource{&url.URL{}, "#", make(map[string]*schemaNode)}
	g := schemaGraph{paths: make(map[string]*schemaNode), resources: map[string]*schemaResource{"": base}, dynamic: make(map[string]*schemaNode)}
	if err := g.index(root, base, "#"); err != nil {
		return false, err
	}
	for _, n := range g.nodes {
		for _, ref := range []struct {
			text    string
			dynamic bool
		}{{n.schema.Ref, false}, {n.schema.DynamicRef, true}} {
			if ref.text == "" {
				continue
			}
			target, err := g.target(n, ref.text, ref.dynamic)
			if err != nil {
				return false, err
			}
			n.all = append(n.all, target)
		}
	}
	for _, n := range g.nodes {
		if err := n.check(); err != nil {
			return false, err
		}
	}
	return g.paths["#"].object, nil
}

/* index uses resource-relative JSON pointers and records identifiers before linking forward references. */
func (g *schemaGraph) index(s *jsonschema.Schema, r *schemaResource, path string) error {
	if s.ID != "" {
		id, err := r.base.Parse(s.ID)
		if err != nil {
			return err
		}
		if g.resources[id.String()] != nil {
			return fmt.Errorf("duplicate schema resource at %s", path)
		}
		r = &schemaResource{id, path, make(map[string]*schemaNode)}
		g.resources[id.String()] = r
	}
	n := &schemaNode{schema: s, resource: r, path: path}
	g.nodes = append(g.nodes, n)
	g.paths[path] = n
	for _, anchor := range []string{s.Anchor, s.DynamicAnchor} {
		if anchor == "" {
			continue
		}
		if r.anchors[anchor] != nil {
			return fmt.Errorf("duplicate schema anchor at %s", path)
		}
		r.anchors[anchor] = n
	}
	if key := s.DynamicAnchor; key != "" {
		/* A dynamic reference can select an outer resource's matching
		anchor. Share the alternatives across references to the same name. */
		if g.dynamic[key] == nil {
			g.dynamic[key] = &schemaNode{schema: &jsonschema.Schema{}, path: "#" + key}
		}
		group := g.dynamic[key]
		group.anyOf = append(group.anyOf, n)
	}
	child := func(value *jsonschema.Schema, keyword string, segments ...string) error {
		if value == nil {
			return nil
		}
		location := schemaLocation(schemaLocation(path, keyword), segments...)
		if err := g.index(value, r, location); err != nil {
			return err
		}
		next := g.paths[location]
		switch keyword {
		case "allOf":
			n.all = append(n.all, next)
		case "anyOf":
			n.anyOf = append(n.anyOf, next)
		case "oneOf":
			n.oneOf = append(n.oneOf, next)
		case "not", "if", "dependentSchemas":
			n.checks = append(n.checks, next)
		case "then", "else":
			if s.If != nil {
				n.checks = append(n.checks, next)
			}
		}
		return nil
	}
	for _, field := range []struct {
		name   string
		values map[string]*jsonschema.Schema
	}{
		{"$defs", s.Defs}, {"definitions", s.Definitions}, {"properties", s.Properties}, {"patternProperties", s.PatternProperties},
		{"dependentSchemas", s.DependentSchemas}, {"dependencies", s.DependencySchemas},
	} {
		for _, key := range slices.Sorted(maps.Keys(field.values)) {
			if err := child(field.values[key], field.name, key); err != nil {
				return err
			}
		}
	}
	for _, field := range []struct {
		name   string
		values []*jsonschema.Schema
	}{
		{"allOf", s.AllOf}, {"anyOf", s.AnyOf}, {"oneOf", s.OneOf}, {"prefixItems", s.PrefixItems}, {"items", s.ItemsArray},
	} {
		for i, v := range field.values {
			if err := child(v, field.name, fmt.Sprint(i)); err != nil {
				return err
			}
		}
	}
	for _, field := range []struct {
		name  string
		value *jsonschema.Schema
	}{
		{"items", s.Items}, {"contains", s.Contains}, {"additionalProperties", s.AdditionalProperties}, {"propertyNames", s.PropertyNames},
		{"unevaluatedItems", s.UnevaluatedItems}, {"unevaluatedProperties", s.UnevaluatedProperties}, {"contentSchema", s.ContentSchema},
		{"additionalItems", s.AdditionalItems}, {"not", s.Not}, {"if", s.If}, {"then", s.Then}, {"else", s.Else},
	} {
		if err := child(field.value, field.name); err != nil {
			return err
		}
	}
	return nil
}

/* target resolves only indexed schema positions. A pointer to an absent optional field is invalid. */
func (g *schemaGraph) target(n *schemaNode, ref string, dynamic bool) (*schemaNode, error) {
	u, err := n.resource.base.Parse(ref)
	if err != nil {
		return nil, err
	}
	fragment := u.Fragment
	u.Fragment, u.RawFragment = "", ""
	if resource := g.resources[u.String()]; resource != nil {
		if fragment == "" || strings.HasPrefix(fragment, "/") {
			if target := g.paths[resource.path+fragment]; target != nil {
				return target, nil
			}
		} else if target := resource.anchors[fragment]; target != nil {
			if dynamic && target.schema.DynamicAnchor == fragment {
				return g.dynamic[fragment], nil
			}
			return target, nil
		}
	}
	return nil, fmt.Errorf("schema %s reference does not identify a local schema", n.path)
}

/* check memoizes shared targets and rejects a back edge only within same-instance evaluation. */
func (n *schemaNode) check() error {
	if n.done {
		return nil
	}
	if n.visiting {
		return fmt.Errorf("schema %s has a reference cycle without descending into a child value", n.path)
	}
	n.visiting = true
	for _, edges := range [][]*schemaNode{n.all, n.anyOf, n.oneOf, n.checks} {
		for _, target := range edges {
			if err := target.check(); err != nil {
				return err
			}
		}
	}
	n.object = allowsObject(n.schema) && !slices.ContainsFunc(n.all, func(child *schemaNode) bool { return !child.object })
	for _, choices := range [][]*schemaNode{n.anyOf, n.oneOf} {
		if len(choices) != 0 && !slices.ContainsFunc(choices, func(child *schemaNode) bool { return child.object }) {
			n.object = false
		}
	}
	n.visiting, n.done = false, true
	return nil
}

/* allowsObject rejects explicit shape exclusions, without trying to prove general schema satisfiability. */
func allowsObject(s *jsonschema.Schema) bool {
	if s.Type != "" && s.Type != "object" || len(s.Types) > 0 && !slices.Contains(s.Types, "object") {
		return false
	}
	isObject := func(value any) bool { _, ok := value.(map[string]any); return ok }
	if s.Const != nil && !isObject(*s.Const) || len(s.Enum) > 0 && !slices.ContainsFunc(s.Enum, isObject) {
		return false
	}
	/* The pinned decoder represents boolean false as {"not":{}}. */
	return s.Not == nil || !reflect.DeepEqual(s.Not, &jsonschema.Schema{}) && !reflect.DeepEqual(s.Not, &jsonschema.Schema{Type: "object"})
}
