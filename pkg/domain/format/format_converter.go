// pkg/domain/format/format_converter.go
package format

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/abhipray-cpu/morpheus/pkg/domain/valueobject"
	"gopkg.in/yaml.v2"
)

// FormatConverter implements format conversion between JSON, YAML, and XML
type FormatConverter struct {
	supportedFormats []Format
}

// NewFormatConverter creates a new format converter
func NewFormatConverter() *FormatConverter {
	return &FormatConverter{
		supportedFormats: []Format{JSON, YAML, XML},
	}
}

// Convert transforms data from source format to target format
func (fc *FormatConverter) Convert(ctx context.Context, input any, from Format, to Format) (any, error) {
	if !fc.SupportsFormat(from) || !fc.SupportsFormat(to) {
		return nil, valueobject.NewValidationError(fmt.Sprintf("unsupported format conversion: %s to %s", from, to))
	}

	if from == to {
		return input, nil
	}

	// Convert source format to intermediate map format
	intermediateData, err := fc.toIntermediate(ctx, input, from)
	if err != nil {
		return nil, err
	}

	// Convert intermediate format to target format
	result, err := fc.fromIntermediate(ctx, intermediateData, to)
	if err != nil {
		return nil, err
	}

	return result, nil
}

// SupportsFormat checks if a format is supported
func (fc *FormatConverter) SupportsFormat(format Format) bool {
	for _, f := range fc.supportedFormats {
		if f == format {
			return true
		}
	}
	return false
}

// SupportedFormats returns list of supported formats
func (fc *FormatConverter) SupportedFormats() []Format {
	return fc.supportedFormats
}

// JSONToYAML converts JSON to YAML
func (fc *FormatConverter) JSONToYAML(ctx context.Context, jsonData any) (any, error) {
	return fc.Convert(ctx, jsonData, JSON, YAML)
}

// JSONToXML converts JSON to XML
func (fc *FormatConverter) JSONToXML(ctx context.Context, jsonData any) (any, error) {
	return fc.Convert(ctx, jsonData, JSON, XML)
}

// YAMLToJSON converts YAML to JSON
func (fc *FormatConverter) YAMLToJSON(ctx context.Context, yamlData any) (any, error) {
	return fc.Convert(ctx, yamlData, YAML, JSON)
}

// YAMLToXML converts YAML to XML
func (fc *FormatConverter) YAMLToXML(ctx context.Context, yamlData any) (any, error) {
	return fc.Convert(ctx, yamlData, YAML, XML)
}

// XMLToJSON converts XML to JSON
func (fc *FormatConverter) XMLToJSON(ctx context.Context, xmlData any) (any, error) {
	return fc.Convert(ctx, xmlData, XML, JSON)
}

// XMLToYAML converts XML to YAML
func (fc *FormatConverter) XMLToYAML(ctx context.Context, xmlData any) (any, error) {
	return fc.Convert(ctx, xmlData, XML, YAML)
}

// toIntermediate converts any format to intermediate map representation
func (fc *FormatConverter) toIntermediate(ctx context.Context, input any, format Format) (map[string]any, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	switch format {
	case JSON:
		return fc.jsonToIntermediate(input)
	case YAML:
		return fc.yamlToIntermediate(input)
	case XML:
		return fc.xmlToIntermediate(input)
	default:
		return nil, valueobject.NewValidationError(fmt.Sprintf("unsupported format: %s", format))
	}
}

// fromIntermediate converts intermediate map representation to target format
func (fc *FormatConverter) fromIntermediate(ctx context.Context, intermediate map[string]any, format Format) (any, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	switch format {
	case JSON:
		return fc.intermediateToJSON(intermediate)
	case YAML:
		return fc.intermediateToYAML(intermediate)
	case XML:
		return fc.intermediateToXML(intermediate)
	default:
		return nil, valueobject.NewValidationError(fmt.Sprintf("unsupported format: %s", format))
	}
}

// jsonToIntermediate converts JSON to intermediate format
func (fc *FormatConverter) jsonToIntermediate(input any) (map[string]any, error) {
	switch v := input.(type) {
	case string:
		var result map[string]any
		if err := json.Unmarshal([]byte(v), &result); err != nil {
			return nil, valueobject.NewValidationError(fmt.Sprintf("invalid JSON: %v", err))
		}
		return result, nil
	case []byte:
		var result map[string]any
		if err := json.Unmarshal(v, &result); err != nil {
			return nil, valueobject.NewValidationError(fmt.Sprintf("invalid JSON: %v", err))
		}
		return result, nil
	case map[string]any:
		return v, nil
	default:
		// Try to marshal to JSON and back
		data, err := json.Marshal(v)
		if err != nil {
			return nil, valueobject.NewValidationError(fmt.Sprintf("cannot convert to intermediate: %v", err))
		}
		var result map[string]any
		if err := json.Unmarshal(data, &result); err != nil {
			return nil, valueobject.NewValidationError(fmt.Sprintf("cannot convert to intermediate: %v", err))
		}
		return result, nil
	}
}

// yamlToIntermediate converts YAML to intermediate format
func (fc *FormatConverter) yamlToIntermediate(input any) (map[string]any, error) {
	switch v := input.(type) {
	case string:
		var result map[string]any
		if err := yaml.Unmarshal([]byte(v), &result); err != nil {
			return nil, valueobject.NewValidationError(fmt.Sprintf("invalid YAML: %v", err))
		}
		return result, nil
	case []byte:
		var result map[string]any
		if err := yaml.Unmarshal(v, &result); err != nil {
			return nil, valueobject.NewValidationError(fmt.Sprintf("invalid YAML: %v", err))
		}
		return result, nil
	case map[string]any:
		return v, nil
	default:
		// Try to marshal to YAML and back
		data, err := yaml.Marshal(v)
		if err != nil {
			return nil, valueobject.NewValidationError(fmt.Sprintf("cannot convert to intermediate: %v", err))
		}
		var result map[string]any
		if err := yaml.Unmarshal(data, &result); err != nil {
			return nil, valueobject.NewValidationError(fmt.Sprintf("cannot convert to intermediate: %v", err))
		}
		return result, nil
	}
}

// xmlToIntermediate converts XML to intermediate format
func (fc *FormatConverter) xmlToIntermediate(input any) (map[string]any, error) {
	var xmlStr string
	switch v := input.(type) {
	case string:
		xmlStr = v
	case []byte:
		xmlStr = string(v)
	default:
		return nil, valueobject.NewValidationError("XML input must be string or []byte")
	}

	// Use a more robust XML parsing approach that handles single-line XML
	result := make(map[string]any)

	// Parse using string manipulation for simple key-value XML
	// Pattern: <tag>value</tag>
	xmlStr = strings.TrimSpace(xmlStr)

	// Skip XML declaration if present
	if strings.HasPrefix(xmlStr, "<?xml") {
		declEnd := strings.Index(xmlStr, "?>")
		if declEnd != -1 {
			xmlStr = strings.TrimSpace(xmlStr[declEnd+2:])
		}
	}

	// Validate basic XML structure
	if !strings.HasPrefix(xmlStr, "<") || !strings.HasSuffix(xmlStr, ">") {
		return nil, valueobject.NewValidationError("invalid XML: malformed structure")
	}

	// Remove root element wrapper if present
	if strings.HasPrefix(xmlStr, "<root>") && strings.HasSuffix(xmlStr, "</root>") {
		xmlStr = xmlStr[6 : len(xmlStr)-7]
	}

	// Parse individual elements
	for xmlStr != "" {
		xmlStr = strings.TrimSpace(xmlStr)
		if !strings.HasPrefix(xmlStr, "<") {
			break
		}

		// Find closing tag
		closeTagStart := strings.Index(xmlStr, "</")
		if closeTagStart == -1 {
			// No closing tag found - this is invalid XML
			return nil, valueobject.NewValidationError("invalid XML: unclosed tag")
		}

		// Extract opening tag
		openTagEnd := strings.Index(xmlStr, ">")
		if openTagEnd == -1 || openTagEnd > closeTagStart {
			return nil, valueobject.NewValidationError("invalid XML: malformed tag")
		}

		openTag := xmlStr[1:openTagEnd]
		openTag = strings.TrimSpace(strings.FieldsFunc(openTag, func(r rune) bool { return r == ' ' })[0])

		// Extract value
		valueStart := openTagEnd + 1
		valueEnd := closeTagStart
		value := xmlStr[valueStart:valueEnd]

		result[openTag] = value

		// Move past this element
		closeTagEnd := strings.Index(xmlStr[closeTagStart:], ">")
		if closeTagEnd == -1 {
			return nil, valueobject.NewValidationError("invalid XML: unclosed closing tag")
		}
		xmlStr = xmlStr[closeTagStart+closeTagEnd+1:]
	}

	return result, nil
}

// intermediateToJSON converts intermediate format to JSON
func (fc *FormatConverter) intermediateToJSON(intermediate map[string]any) (any, error) {
	data, err := json.MarshalIndent(intermediate, "", "  ")
	if err != nil {
		return nil, valueobject.NewValidationError(fmt.Sprintf("cannot convert to JSON: %v", err))
	}
	return string(data), nil
}

// intermediateToYAML converts intermediate format to YAML
func (fc *FormatConverter) intermediateToYAML(intermediate map[string]any) (any, error) {
	data, err := yaml.Marshal(intermediate)
	if err != nil {
		return nil, valueobject.NewValidationError(fmt.Sprintf("cannot convert to YAML: %v", err))
	}
	return string(data), nil
}

// intermediateToXML converts intermediate format to XML
func (fc *FormatConverter) intermediateToXML(intermediate map[string]any) (any, error) {
	// Create simple XML representation
	var root strings.Builder
	root.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	root.WriteString("<root>\n")

	for k, v := range intermediate {
		root.WriteString(fmt.Sprintf("  <%s>%v</%s>\n", k, v, k))
	}

	root.WriteString("</root>")
	return root.String(), nil
}

// FormatDetectorImpl implements FormatDetector
type FormatDetectorImpl struct{}

// NewFormatDetector creates a new format detector
func NewFormatDetector() *FormatDetectorImpl {
	return &FormatDetectorImpl{}
}

// Detect analyzes data and returns detected format
func (fd *FormatDetectorImpl) Detect(data []byte) Format {
	if fd.isJSON(data) {
		return JSON
	}
	if fd.isXML(data) {
		return XML
	}
	if fd.isYAML(data) {
		return YAML
	}
	return Format("unknown")
}

// CanDetect checks if detector can analyze this data
func (fd *FormatDetectorImpl) CanDetect(data []byte) bool {
	return fd.isJSON(data) || fd.isXML(data) || fd.isYAML(data)
}

func (fd *FormatDetectorImpl) isJSON(data []byte) bool {
	trimmed := strings.TrimSpace(string(data))
	return (strings.HasPrefix(trimmed, "{") && strings.HasSuffix(trimmed, "}")) ||
		(strings.HasPrefix(trimmed, "[") && strings.HasSuffix(trimmed, "]"))
}

func (fd *FormatDetectorImpl) isXML(data []byte) bool {
	trimmed := strings.TrimSpace(string(data))
	return strings.HasPrefix(trimmed, "<") && strings.HasSuffix(trimmed, ">")
}

func (fd *FormatDetectorImpl) isYAML(data []byte) bool {
	trimmed := strings.TrimSpace(string(data))
	// YAML typically has colons and indentation
	return strings.Contains(trimmed, ":") && !strings.HasPrefix(trimmed, "{")
}
