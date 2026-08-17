// Package schema implements a minimal, dependency-free schema format: a
// named event type has a set of required fields and an expected JSON type
// for each. It is intentionally not full JSON Schema — the goal is to give
// every producer in the mesh a shared, versionable contract to publish
// against, not to reimplement a spec.
package schema

import (
	"encoding/json"
	"fmt"
)

type FieldType string

const (
	TypeString FieldType = "string"
	TypeNumber FieldType = "number"
	TypeBool   FieldType = "bool"
)

type Schema struct {
	EventType string               `json:"event_type"`
	Version   int                  `json:"version"`
	Fields    map[string]FieldType `json:"fields"`
	Required  []string             `json:"required"`
}

// Validate checks a JSON payload against the schema: every required field
// must be present, and every field present with a declared type must match
// that type. Fields not declared in the schema are ignored (forward
// compatible with additive payload changes).
func (s *Schema) Validate(payload json.RawMessage) error {
	var decoded map[string]any
	if err := json.Unmarshal(payload, &decoded); err != nil {
		return fmt.Errorf("payload is not a JSON object: %w", err)
	}

	for _, field := range s.Required {
		if _, ok := decoded[field]; !ok {
			return fmt.Errorf("missing required field %q", field)
		}
	}

	for field, want := range s.Fields {
		v, ok := decoded[field]
		if !ok {
			continue
		}
		if !matchesType(v, want) {
			return fmt.Errorf("field %q: expected %s, got %T", field, want, v)
		}
	}

	return nil
}

func matchesType(v any, want FieldType) bool {
	switch want {
	case TypeString:
		_, ok := v.(string)
		return ok
	case TypeNumber:
		_, ok := v.(float64) // encoding/json decodes all JSON numbers as float64
		return ok
	case TypeBool:
		_, ok := v.(bool)
		return ok
	default:
		return true
	}
}
