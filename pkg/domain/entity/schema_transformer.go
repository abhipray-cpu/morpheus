package entity

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/abhipray-cpu/morpheus/pkg/domain/valueobject"
)

// ============================================================================
// Schema Validator Transformer
// ============================================================================

// SchemaRule defines a single field validation rule within a schema.
type SchemaRule struct {
	Type      string      `json:"type"`                // "string", "number", "bool", "array", "object"
	Required  bool        `json:"required,omitempty"`   // whether field must be present
	MinLength *int        `json:"min_length,omitempty"` // string min length
	MaxLength *int        `json:"max_length,omitempty"` // string max length
	Min       *float64    `json:"min,omitempty"`        // numeric minimum
	Max       *float64    `json:"max,omitempty"`        // numeric maximum
	Pattern   string      `json:"pattern,omitempty"`    // regex pattern for strings
	Enum      []string    `json:"enum,omitempty"`       // allowed values
	Default   any `json:"default,omitempty"`    // default value if missing
}

// SchemaDefinition defines the schema that maps field names to rules.
type SchemaDefinition struct {
	Fields map[string]*SchemaRule `json:"fields"`
}

// SchemaValidatorTransformer validates a map against a schema definition.
// If a field is missing and has a Default, the default is applied.
// Returns the (possibly amended) data or an error listing all violations.
type SchemaValidatorTransformer struct {
	schema *SchemaDefinition
}

// NewSchemaValidatorTransformer creates a schema validator.
func NewSchemaValidatorTransformer(schema *SchemaDefinition) *SchemaValidatorTransformer {
	return &SchemaValidatorTransformer{schema: schema}
}

func (t *SchemaValidatorTransformer) Name() string { return "schema_validate" }
func (t *SchemaValidatorTransformer) Version() string {
	return "1.0.0"
}
func (t *SchemaValidatorTransformer) Description() string {
	return "Validates data against a schema definition and applies defaults"
}
func (t *SchemaValidatorTransformer) Category() string { return "schema" }

func (t *SchemaValidatorTransformer) Validate(input any) error {
	if input == nil {
		return valueobject.NewValidationError("input cannot be nil")
	}
	if _, ok := input.(map[string]any); !ok {
		return valueobject.NewValidationError("input must be map[string]any")
	}
	return nil
}

func (t *SchemaValidatorTransformer) Transform(ctx *TransformContext, input any) (any, error) {
	data, ok := input.(map[string]any)
	if !ok {
		return nil, valueobject.NewValidationError("input must be map[string]any")
	}

	// Copy data so we don't mutate the original
	result := make(map[string]any, len(data))
	for k, v := range data {
		result[k] = v
	}

	var violations []string

	for field, rule := range t.schema.Fields {
		val, exists := result[field]

		// Required check
		if !exists {
			if rule.Required {
				if rule.Default != nil {
					result[field] = rule.Default
					continue
				}
				violations = append(violations, fmt.Sprintf("field %q is required", field))
				continue
			}
			if rule.Default != nil {
				result[field] = rule.Default
			}
			continue
		}

		// Type check
		if msg := t.checkType(field, val, rule); msg != "" {
			violations = append(violations, msg)
			continue
		}

		// String-specific validations
		if str, isStr := val.(string); isStr && rule.Type == "string" {
			if rule.MinLength != nil && len(str) < *rule.MinLength {
				violations = append(violations, fmt.Sprintf("field %q length %d < min %d", field, len(str), *rule.MinLength))
			}
			if rule.MaxLength != nil && len(str) > *rule.MaxLength {
				violations = append(violations, fmt.Sprintf("field %q length %d > max %d", field, len(str), *rule.MaxLength))
			}
			if rule.Pattern != "" {
				if matched, _ := regexp.MatchString(rule.Pattern, str); !matched {
					violations = append(violations, fmt.Sprintf("field %q does not match pattern %q", field, rule.Pattern))
				}
			}
			if len(rule.Enum) > 0 && !containsStr(rule.Enum, str) {
				violations = append(violations, fmt.Sprintf("field %q value %q not in enum %v", field, str, rule.Enum))
			}
		}

		// Numeric validations
		if rule.Type == "number" {
			num, err := toFloat64(val)
			if err == nil {
				if rule.Min != nil && num < *rule.Min {
					violations = append(violations, fmt.Sprintf("field %q value %v < min %v", field, num, *rule.Min))
				}
				if rule.Max != nil && num > *rule.Max {
					violations = append(violations, fmt.Sprintf("field %q value %v > max %v", field, num, *rule.Max))
				}
			}
		}
	}

	if len(violations) > 0 {
		return nil, fmt.Errorf("schema validation failed: %s", strings.Join(violations, "; "))
	}

	return result, nil
}

func (t *SchemaValidatorTransformer) checkType(field string, val any, rule *SchemaRule) string {
	switch rule.Type {
	case "string":
		if _, ok := val.(string); !ok {
			return fmt.Sprintf("field %q expected string, got %T", field, val)
		}
	case "number":
		if !isNumeric(val) {
			return fmt.Sprintf("field %q expected number, got %T", field, val)
		}
	case "bool":
		if _, ok := val.(bool); !ok {
			return fmt.Sprintf("field %q expected bool, got %T", field, val)
		}
	case "array":
		if _, ok := val.([]any); !ok {
			return fmt.Sprintf("field %q expected array, got %T", field, val)
		}
	case "object":
		if _, ok := val.(map[string]any); !ok {
			return fmt.Sprintf("field %q expected object, got %T", field, val)
		}
	}
	return ""
}

func containsStr(list []string, val string) bool {
	for _, item := range list {
		if item == val {
			return true
		}
	}
	return false
}
