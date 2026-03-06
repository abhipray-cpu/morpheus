// pkg/domain/format/converter.go
package format

import "context"

// Format represents supported data formats
type Format string

const (
	JSON Format = "json"
	YAML Format = "yaml"
	XML  Format = "xml"
)

// ConversionResult holds the result of a format conversion
type ConversionResult struct {
	Data   any
	Format Format
	Error  error
}

// Converter defines the interface for format conversion
type Converter interface {
	// Convert transforms data from source format to target format
	Convert(ctx context.Context, input any, from Format, to Format) (any, error)

	// SupportsFormat checks if a format is supported
	SupportsFormat(format Format) bool

	// SupportedFormats returns list of supported formats
	SupportedFormats() []Format
}

// FormatDetector attempts to detect format of raw data
type FormatDetector interface {
	// Detect analyzes data and returns detected format
	Detect(data []byte) Format

	// CanDetect checks if detector can analyze this data
	CanDetect(data []byte) bool
}

// UniversalConverter converts between any supported formats
type UniversalConverter interface {
	// JSON to YAML
	JSONToYAML(ctx context.Context, jsonData any) (any, error)

	// JSON to XML
	JSONToXML(ctx context.Context, jsonData any) (any, error)

	// YAML to JSON
	YAMLToJSON(ctx context.Context, yamlData any) (any, error)

	// YAML to XML
	YAMLToXML(ctx context.Context, yamlData any) (any, error)

	// XML to JSON
	XMLToJSON(ctx context.Context, xmlData any) (any, error)

	// XML to YAML
	XMLToYAML(ctx context.Context, xmlData any) (any, error)
}
