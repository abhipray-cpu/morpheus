package entity

import (
	"bytes"
	"text/template"

	"github.com/abhipray-cpu/morpheus/pkg/domain/valueobject"
)

// ============================================================================
// Template Transformer
// ============================================================================

// TemplateTransformer renders a Go text/template with the input data.
// Input must be a map[string]any that is passed as the dot context.
//
// Example:
//
//	tmpl := "Hello, {{.name}}!"
//	input := map[string]any{"name": "Alice"}
//	→ "Hello, Alice!"
type TemplateTransformer struct {
	name     string
	compiled *template.Template
}

// NewTemplateTransformer creates a template transformer with the given
// template string. Returns an error if the template cannot be parsed.
func NewTemplateTransformer(name, tmpl string) (*TemplateTransformer, error) {
	compiled, err := template.New(name).Parse(tmpl)
	if err != nil {
		return nil, err
	}
	return &TemplateTransformer{name: name, compiled: compiled}, nil
}

// MustTemplateTransformer is like NewTemplateTransformer but panics on error.
func MustTemplateTransformer(name, tmpl string) *TemplateTransformer {
	t, err := NewTemplateTransformer(name, tmpl)
	if err != nil {
		panic(err)
	}
	return t
}

func (t *TemplateTransformer) Name() string        { return "template_" + t.name }
func (t *TemplateTransformer) Version() string     { return "1.0.0" }
func (t *TemplateTransformer) Description() string { return "Renders a Go template with input data" }
func (t *TemplateTransformer) Category() string    { return "template" }

func (t *TemplateTransformer) Validate(input any) error {
	if input == nil {
		return valueobject.NewValidationError("input cannot be nil")
	}
	// Accept any type — Go templates can work with structs, maps, etc.
	return nil
}

func (t *TemplateTransformer) Transform(ctx *TransformContext, input any) (any, error) {
	var buf bytes.Buffer
	if err := t.compiled.Execute(&buf, input); err != nil {
		return nil, err
	}
	return buf.String(), nil
}
