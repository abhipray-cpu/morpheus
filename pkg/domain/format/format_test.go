// pkg/domain/format/format_test.go
package format_test

import (
	"context"
	"testing"

	"github.com/abhipray-cpu/morpheus/pkg/domain/format"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Converter Interface Tests
func TestFormatConverter_SupportsFormat_JSON(t *testing.T) {
	converter := format.NewFormatConverter()
	assert.True(t, converter.SupportsFormat(format.JSON))
}

func TestFormatConverter_SupportsFormat_YAML(t *testing.T) {
	converter := format.NewFormatConverter()
	assert.True(t, converter.SupportsFormat(format.YAML))
}

func TestFormatConverter_SupportsFormat_XML(t *testing.T) {
	converter := format.NewFormatConverter()
	assert.True(t, converter.SupportsFormat(format.XML))
}

func TestFormatConverter_SupportedFormats_ReturnsAll(t *testing.T) {
	converter := format.NewFormatConverter()
	formats := converter.SupportedFormats()
	assert.Equal(t, 3, len(formats))
	assert.Contains(t, formats, format.JSON)
	assert.Contains(t, formats, format.YAML)
	assert.Contains(t, formats, format.XML)
}

// JSON to YAML Conversion
func TestFormatConverter_JSONToYAML_Simple(t *testing.T) {
	converter := format.NewFormatConverter()
	jsonData := `{"name": "John", "age": 30}`

	result, err := converter.JSONToYAML(context.Background(), jsonData)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	resultStr, ok := result.(string)
	assert.True(t, ok)
	assert.Contains(t, resultStr, "name:")
	assert.Contains(t, resultStr, "John")
}

// JSON to XML Conversion
func TestFormatConverter_JSONToXML_Simple(t *testing.T) {
	converter := format.NewFormatConverter()
	jsonData := map[string]any{"name": "John", "age": 30}

	result, err := converter.JSONToXML(context.Background(), jsonData)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	resultStr, ok := result.(string)
	assert.True(t, ok)
	assert.Contains(t, resultStr, "<")
	assert.Contains(t, resultStr, ">")
}

// YAML to JSON Conversion
func TestFormatConverter_YAMLToJSON_Simple(t *testing.T) {
	converter := format.NewFormatConverter()
	yamlData := `name: John
age: 30`

	result, err := converter.YAMLToJSON(context.Background(), yamlData)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	resultStr, ok := result.(string)
	assert.True(t, ok)
	assert.Contains(t, resultStr, "name")
	assert.Contains(t, resultStr, "John")
}

// YAML to XML Conversion
func TestFormatConverter_YAMLToXML_Simple(t *testing.T) {
	converter := format.NewFormatConverter()
	yamlData := `name: John
age: 30`

	result, err := converter.YAMLToXML(context.Background(), yamlData)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.NotEmpty(t, result)
}

// XML to JSON Conversion
func TestFormatConverter_XMLToJSON_Simple(t *testing.T) {
	converter := format.NewFormatConverter()
	xmlData := `<root><name>John</name><age>30</age></root>`

	result, err := converter.XMLToJSON(context.Background(), xmlData)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	resultStr, ok := result.(string)
	assert.True(t, ok)
	assert.Contains(t, resultStr, "name")
	assert.Contains(t, resultStr, "John")
}

// XML to YAML Conversion
func TestFormatConverter_XMLToYAML_Simple(t *testing.T) {
	converter := format.NewFormatConverter()
	xmlData := `<root><name>John</name><age>30</age></root>`

	result, err := converter.XMLToYAML(context.Background(), xmlData)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	resultStr, ok := result.(string)
	assert.True(t, ok)
	assert.Contains(t, resultStr, ":")
}

// Conversion with same format returns original
func TestFormatConverter_Convert_SameFormat_ReturnsSame(t *testing.T) {
	converter := format.NewFormatConverter()
	data := map[string]any{"test": "data"}

	result, err := converter.Convert(context.Background(), data, format.JSON, format.JSON)

	assert.NoError(t, err)
	assert.Equal(t, data, result)
}

// Conversion with unsupported format returns error
func TestFormatConverter_Convert_UnsupportedFormat_ReturnsError(t *testing.T) {
	converter := format.NewFormatConverter()

	result, err := converter.Convert(context.Background(), `{}`, format.Format("proto"), format.JSON)

	assert.Error(t, err)
	assert.Nil(t, result)
}

// Context cancellation
func TestFormatConverter_Convert_ContextCancellation(t *testing.T) {
	converter := format.NewFormatConverter()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	result, err := converter.Convert(ctx, `{}`, format.JSON, format.YAML)

	assert.Error(t, err)
	assert.Equal(t, context.Canceled, err)
	assert.Nil(t, result)
}

// FormatDetector Tests
func TestFormatDetector_Detect_JSON(t *testing.T) {
	detector := format.NewFormatDetector()
	data := []byte(`{"name": "John"}`)

	result := detector.Detect(data)

	assert.Equal(t, format.JSON, result)
}

func TestFormatDetector_Detect_XML(t *testing.T) {
	detector := format.NewFormatDetector()
	data := []byte(`<root><name>John</name></root>`)

	result := detector.Detect(data)

	assert.Equal(t, format.XML, result)
}

func TestFormatDetector_Detect_YAML(t *testing.T) {
	detector := format.NewFormatDetector()
	data := []byte(`name: John
age: 30`)

	result := detector.Detect(data)

	assert.Equal(t, format.YAML, result)
}

func TestFormatDetector_Detect_Array(t *testing.T) {
	detector := format.NewFormatDetector()
	data := []byte(`[1, 2, 3]`)

	result := detector.Detect(data)

	assert.Equal(t, format.JSON, result)
}

func TestFormatDetector_CanDetect_ValidData(t *testing.T) {
	detector := format.NewFormatDetector()

	tests := []struct {
		name string
		data []byte
	}{
		{"JSON object", []byte(`{}`)},
		{"JSON array", []byte(`[]`)},
		{"XML", []byte(`<root></root>`)},
		{"YAML", []byte(`key: value`)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.True(t, detector.CanDetect(tt.data))
		})
	}
}

func TestFormatDetector_CanDetect_InvalidData(t *testing.T) {
	detector := format.NewFormatDetector()

	tests := []struct {
		name string
		data []byte
	}{
		{"Empty", []byte(``)},
		{"Random text", []byte(`hello world`)},
		{"Plain number", []byte(`123`)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.False(t, detector.CanDetect(tt.data))
		})
	}
}

// Integration Tests
func TestFormatConverter_RoundTrip_JSON_YAML_JSON(t *testing.T) {
	converter := format.NewFormatConverter()
	original := `{"name": "John", "age": 30}`

	// JSON -> YAML
	yaml, err := converter.JSONToYAML(context.Background(), original)
	require.NoError(t, err)

	// YAML -> JSON
	result, err := converter.YAMLToJSON(context.Background(), yaml)
	require.NoError(t, err)

	// Should contain same data
	resultStr, _ := result.(string)
	assert.Contains(t, resultStr, "John")
	assert.Contains(t, resultStr, "30")
}

func TestFormatConverter_RoundTrip_XML_JSON_XML(t *testing.T) {
	converter := format.NewFormatConverter()
	original := map[string]any{"name": "John", "age": 30}

	// Map -> XML
	xml, err := converter.JSONToXML(context.Background(), original)
	require.NoError(t, err)

	// XML -> JSON
	json, err := converter.XMLToJSON(context.Background(), xml)
	require.NoError(t, err)

	// JSON should contain data
	jsonStr, _ := json.(string)
	assert.Contains(t, jsonStr, "John")
}

func TestFormatConverter_HandlesNestedStructures(t *testing.T) {
	converter := format.NewFormatConverter()
	data := map[string]any{
		"user": map[string]any{
			"name":  "John",
			"email": "john@example.com",
		},
	}

	// JSON -> YAML
	yaml, err := converter.JSONToYAML(context.Background(), data)
	require.NoError(t, err)

	yamlStr, _ := yaml.(string)
	assert.Contains(t, yamlStr, "user:")
	assert.Contains(t, yamlStr, "name:")
	assert.Contains(t, yamlStr, "John")
}

func TestFormatConverter_HandlesErrors_InvalidJSON(t *testing.T) {
	converter := format.NewFormatConverter()
	invalidJSON := `{invalid json}`

	result, err := converter.JSONToYAML(context.Background(), invalidJSON)

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "invalid JSON")
}

func TestFormatConverter_HandlesErrors_InvalidYAML(t *testing.T) {
	converter := format.NewFormatConverter()
	invalidYAML := `[unclosed array`

	result, err := converter.YAMLToJSON(context.Background(), invalidYAML)

	assert.Error(t, err)
	assert.Nil(t, result)
}

func TestFormatConverter_HandlesErrors_InvalidXML(t *testing.T) {
	converter := format.NewFormatConverter()
	invalidXML := `<unclosed tag`

	result, err := converter.XMLToJSON(context.Background(), invalidXML)

	assert.Error(t, err)
	assert.Nil(t, result)
}

func TestFormatConverter_AllImplementInterfaces(t *testing.T) {
	converter := format.NewFormatConverter()
	var _ format.Converter = converter
	var _ format.UniversalConverter = converter

	detector := format.NewFormatDetector()
	var _ format.FormatDetector = detector
}
