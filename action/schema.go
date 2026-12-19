package action

import (
	"encoding/json"
	"fmt"
	"slices"

	"github.com/agenticcliorchestra/aclio-go/jsonschema"
)

// Targeting says which kinds of Target an agent may use.
type Targeting struct {
	Selector bool // target elements by CSS selector
	Point    bool // target elements by viewport coordinates
}

// Schema returns the JSON schema of one Action restricted to types and
// targeting, in dialect (aclio.SchemaDialect gives a provider's).
//
// In jsonschema.DialectClaude it is a {type, data} object whose type enum
// lists types (in the given order) and whose data is the union of their
// payload fields, all optional. Which data fields belong to which type is
// enforced by Validate and the prompt, not the schema.
//
// In jsonschema.DialectOpenAIStrict (Codex) it is an anyOf of whole
// envelopes, one per type in the given order: a closed {type, data} object
// whose type is that one type and whose data is its payload alone, every
// field required and an optional one nullable, so each type's fields are
// tied to it. Nest it in an object: strict structured outputs refuse an
// anyOf at the root.
//
// In both, target kinds that targeting disallows are removed, and target
// disappears entirely when neither kind is allowed. Unknown or duplicate
// types are an error, as is a type that needs a target when targeting allows
// none, and an unknown dialect.
func Schema(types []Type, targeting Targeting, dialect jsonschema.Dialect) (map[string]any, error) {
	if dialect != jsonschema.DialectClaude && dialect != jsonschema.DialectOpenAIStrict {
		return nil, fmt.Errorf("action: unknown schema dialect %d", dialect)
	}
	if len(types) == 0 {
		return nil, fmt.Errorf("action: no action types given")
	}
	payloads := make([]any, 0, len(types))
	enum := make([]any, 0, len(types))
	seen := map[Type]bool{}
	for _, t := range types {
		if seen[t] {
			return nil, fmt.Errorf("action: duplicate action type %q", t)
		}
		seen[t] = true
		e, ok := lookup(t)
		if !ok {
			return nil, fmt.Errorf("action: unknown action type %q", t)
		}
		if e.target == targetRequired && !targeting.Selector && !targeting.Point {
			return nil, fmt.Errorf("action: %q needs a target but targeting allows neither selector nor point", t)
		}
		payloads = append(payloads, e.payload)
		enum = append(enum, string(t))
	}

	if dialect == jsonschema.DialectOpenAIStrict {
		return strictSchema(types, payloads, targeting)
	}

	data, err := jsonschema.UnionOf(payloads...)
	if err != nil {
		return nil, err
	}
	restrictTarget(data, targeting)

	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"type": map[string]any{"type": "string", "enum": enum},
			"data": data,
		},
		"required": []string{"type", "data"},
	}, nil
}

// strictSchema is Schema's jsonschema.DialectOpenAIStrict form: an anyOf of
// one closed {type, data} envelope per type, data being the type's payload
// with its target restricted to targeting.
func strictSchema(types []Type, payloads []any, targeting Targeting) (map[string]any, error) {
	variants := make([]any, len(types))
	for i, t := range types {
		data, err := jsonschema.FromTypeFor(jsonschema.DialectOpenAIStrict, payloads[i])
		if err != nil {
			return nil, err
		}
		restrictTarget(data, targeting)
		variants[i] = map[string]any{
			"type":                 "object",
			"additionalProperties": false,
			"required":             []string{"type", "data"},
			"properties": map[string]any{
				"type": map[string]any{"type": "string", "enum": []any{string(t)}},
				"data": data,
			},
		}
	}
	return map[string]any{"anyOf": variants}, nil
}

// restrictTarget removes the target kinds targeting disallows from the data
// object schema, and target itself when no kind is left. A name removed from
// an object's properties leaves its required too (strict mode lists every
// property there), and a nullable target (an anyOf with null, as strict mode
// writes an optional one) is restricted inside the anyOf.
func restrictTarget(data map[string]any, targeting Targeting) {
	props, _ := data["properties"].(map[string]any)
	target, ok := props["target"].(map[string]any)
	if !ok {
		return
	}
	if !targeting.Selector && !targeting.Point {
		deleteProperty(data, "target")
		return
	}
	obj := target
	if variants, ok := target["anyOf"].([]any); ok {
		for _, v := range variants {
			if m, ok := v.(map[string]any); ok && m["type"] == "object" {
				obj = m
			}
		}
	}
	if !targeting.Selector {
		deleteProperty(obj, "selector")
	}
	if !targeting.Point {
		deleteProperty(obj, "point")
	}
}

// deleteProperty removes name from the object schema obj's properties and
// required.
func deleteProperty(obj map[string]any, name string) {
	if props, ok := obj["properties"].(map[string]any); ok {
		delete(props, name)
	}
	if req, ok := obj["required"].([]string); ok {
		obj["required"] = slices.DeleteFunc(slices.Clone(req), func(s string) bool { return s == name })
	}
}

// Compact returns d as a JSON object with zero-valued top-level fields ("", 0,
// false, null) dropped, so it shows only the fields in use. Handy for showing
// actions to an agent, e.g. in prompt examples.
func Compact(d Data) map[string]any {
	b, _ := json.Marshal(d)
	m := map[string]any{}
	_ = json.Unmarshal(b, &m)
	for k, v := range m {
		switch x := v.(type) {
		case nil:
			delete(m, k)
		case string:
			if x == "" {
				delete(m, k)
			}
		case float64:
			if x == 0 {
				delete(m, k)
			}
		case bool:
			if !x {
				delete(m, k)
			}
		}
	}
	return m
}
