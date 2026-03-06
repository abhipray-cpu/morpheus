package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/abhipray-cpu/morpheus/pkg/domain/entity"
	"gopkg.in/yaml.v3"
)

// ============================================================================
// Configuration Types
// ============================================================================

type Config struct {
	Transformers []TransformerConfig `yaml:"transformers"`
	TestData     []TestCase          `yaml:"testData"`
}

type TransformerConfig struct {
	Type        string                 `yaml:"type"`
	Description string                 `yaml:"description"`
	Config      map[string]any `yaml:"config"`
}

type TestCase struct {
	Input    map[string]any `yaml:"input"`
	Expected map[string]any `yaml:"expected"`
}

// ============================================================================
// Transformer Factory
// ============================================================================

type TransformerFactory struct {
	registry map[string]func(map[string]any) entity.Transformer
}

func NewTransformerFactory() *TransformerFactory {
	factory := &TransformerFactory{
		registry: make(map[string]func(map[string]any) entity.Transformer),
	}

	// Register built-in transformers
	factory.RegisterBuiltIn()

	return factory
}

func (f *TransformerFactory) RegisterBuiltIn() {
	// String transformers
	f.Register("lowercase", func(cfg map[string]any) entity.Transformer {
		return entity.NewLowerCaseTransformer()
	})

	f.Register("uppercase", func(cfg map[string]any) entity.Transformer {
		return entity.NewUpperCaseTransformer()
	})

	f.Register("trim", func(cfg map[string]any) entity.Transformer {
		return entity.NewTrimTransformer()
	})

	// Custom transformers
	f.Register("replace", func(cfg map[string]any) entity.Transformer {
		field := ""
		if v, ok := cfg["field"]; ok {
			field = v.(string)
		}
		old := cfg["old"].(string)
		new := cfg["new"].(string)
		return NewReplaceTransformer(field, old, new)
	})

	f.Register("email_mask", func(cfg map[string]any) entity.Transformer {
		fields := []string{"email"}
		if v, ok := cfg["fields"]; ok {
			if fieldList, ok := v.([]any); ok {
				fields = make([]string, len(fieldList))
				for i, f := range fieldList {
					fields[i] = f.(string)
				}
			}
		}
		return NewEmailMaskTransformer(fields)
	})

	f.Register("phone_mask", func(cfg map[string]any) entity.Transformer {
		fields := []string{"phone"}
		if v, ok := cfg["fields"]; ok {
			if fieldList, ok := v.([]any); ok {
				fields = make([]string, len(fieldList))
				for i, f := range fieldList {
					fields[i] = f.(string)
				}
			}
		}
		return NewPhoneMaskTransformer(fields)
	})
}

func (f *TransformerFactory) Register(name string, creator func(map[string]any) entity.Transformer) {
	f.registry[name] = creator
}

func (f *TransformerFactory) Create(transformerType string, config map[string]any) (entity.Transformer, error) {
	creator, exists := f.registry[transformerType]
	if !exists {
		return nil, fmt.Errorf("unknown transformer type: %s", transformerType)
	}

	return creator(config), nil
}

func (f *TransformerFactory) CreateChain(configs []TransformerConfig) ([]entity.Transformer, error) {
	transformers := make([]entity.Transformer, 0, len(configs))

	for _, cfg := range configs {
		transformer, err := f.Create(cfg.Type, cfg.Config)
		if err != nil {
			return nil, fmt.Errorf("failed to create transformer %s: %w", cfg.Type, err)
		}
		transformers = append(transformers, transformer)
	}

	return transformers, nil
}

// ============================================================================
// Custom Transformers
// ============================================================================

// ReplaceTransformer replaces strings
type ReplaceTransformer struct {
	field string
	old   string
	new   string
}

func NewReplaceTransformer(field, old, new string) *ReplaceTransformer {
	return &ReplaceTransformer{field: field, old: old, new: new}
}

func (t *ReplaceTransformer) Name() string        { return "replace" }
func (t *ReplaceTransformer) Version() string     { return "1.0.0" }
func (t *ReplaceTransformer) Description() string { return "Replace string patterns" }
func (t *ReplaceTransformer) Category() string    { return "string" }

func (t *ReplaceTransformer) Transform(ctx *entity.TransformContext, input any) (any, error) {
	str, ok := input.(string)
	if !ok {
		return input, nil
	}
	return strings.ReplaceAll(str, t.old, t.new), nil
}

func (t *ReplaceTransformer) Validate(input any) error {
	return nil
}

// EmailMaskTransformer masks email addresses
type EmailMaskTransformer struct {
	fields []string
}

func NewEmailMaskTransformer(fields []string) *EmailMaskTransformer {
	return &EmailMaskTransformer{fields: fields}
}

func (t *EmailMaskTransformer) Name() string        { return "email_mask" }
func (t *EmailMaskTransformer) Version() string     { return "1.0.0" }
func (t *EmailMaskTransformer) Description() string { return "Mask email addresses for privacy" }
func (t *EmailMaskTransformer) Category() string    { return "privacy" }

func (t *EmailMaskTransformer) Transform(ctx *entity.TransformContext, input any) (any, error) {
	str, ok := input.(string)
	if !ok {
		return input, nil
	}

	// Mask email: user@domain.com → u***@domain.com
	parts := strings.Split(str, "@")
	if len(parts) == 2 {
		username := parts[0]
		if len(username) > 0 {
			masked := string(username[0]) + "***"
			return masked + "@" + parts[1], nil
		}
	}

	return str, nil
}

func (t *EmailMaskTransformer) Validate(input any) error {
	return nil
}

// PhoneMaskTransformer masks phone numbers
type PhoneMaskTransformer struct {
	fields []string
}

func NewPhoneMaskTransformer(fields []string) *PhoneMaskTransformer {
	return &PhoneMaskTransformer{fields: fields}
}

func (t *PhoneMaskTransformer) Name() string        { return "phone_mask" }
func (t *PhoneMaskTransformer) Version() string     { return "1.0.0" }
func (t *PhoneMaskTransformer) Description() string { return "Mask phone numbers for privacy" }
func (t *PhoneMaskTransformer) Category() string    { return "privacy" }

func (t *PhoneMaskTransformer) Transform(ctx *entity.TransformContext, input any) (any, error) {
	str, ok := input.(string)
	if !ok {
		return input, nil
	}

	// Mask phone: 555-123-4567 → ***-***-4567
	parts := strings.Split(str, "-")
	if len(parts) == 3 {
		return "***-***-" + parts[2], nil
	}

	return str, nil
}

func (t *PhoneMaskTransformer) Validate(input any) error {
	return nil
}

// ============================================================================
// Main Application
// ============================================================================

func main() {
	configPath := flag.String("config", "config.simple.yaml", "Path to configuration file")
	flag.Parse()

	fmt.Println("===========================================")
	fmt.Println("Transformer Factory Example")
	fmt.Println("===========================================")
	fmt.Printf("Using config: %s\n\n", *configPath)

	// Load configuration
	config, err := loadConfig(*configPath)
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Create factory and build transformer chain
	factory := NewTransformerFactory()
	transformers, err := factory.CreateChain(config.Transformers)
	if err != nil {
		log.Fatalf("Failed to create transformers: %v", err)
	}

	// Display transformer pipeline
	fmt.Println("1. PIPELINE: Transformer chain created")
	for i, t := range transformers {
		fmt.Printf("   %d. %s - %s\n", i+1, t.Name(), t.Description())
	}

	// Run test cases
	fmt.Println("\n2. TRANSFORM: Processing test data...")
	ctx := entity.NewTransformContext()

	for i, testCase := range config.TestData {
		fmt.Printf("\n   Test Case %d:\n", i+1)
		fmt.Printf("   Input: %v\n", testCase.Input)

		// Apply transformers to each field
		result := make(map[string]any)
		for key, value := range testCase.Input {
			transformed := value

			// Apply each transformer in the chain
			for _, transformer := range transformers {
				var err error
				transformed, err = transformer.Transform(ctx, transformed)
				if err != nil {
					log.Printf("   ⚠️  Transform error on field %s: %v", key, err)
					break
				}
			}

			result[key] = transformed
		}

		fmt.Printf("   Output: %v\n", result)

		// Check if matches expected
		if testCase.Expected != nil {
			matches := true
			for key, expectedVal := range testCase.Expected {
				if result[key] != expectedVal {
					matches = false
					fmt.Printf("   ❌ Mismatch on '%s': expected %v, got %v\n",
						key, expectedVal, result[key])
				}
			}
			if matches {
				fmt.Println("   ✅ Output matches expected result")
			}
		}
	}

	fmt.Println("\n===========================================")
	fmt.Println("✅ Demo complete!")
	fmt.Println("===========================================")
	fmt.Println("\nTry running with different configs:")
	fmt.Println("  go run . -config config.simple.yaml    # Single transformer")
	fmt.Println("  go run . -config config.chain.yaml     # Chained transformers")
	fmt.Println("  go run . -config config.custom.yaml    # Custom transformers")
}

func loadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config: %w", err)
	}

	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	return &config, nil
}
