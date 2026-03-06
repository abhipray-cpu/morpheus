// pkg/domain/streaming/streaming_test.go
package streaming_test

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/abhipray-cpu/morpheus/pkg/domain/streaming"
	"github.com/stretchr/testify/assert"
)

// JSON Parser Tests
func TestJSONParser_Format_ReturnsJSON(t *testing.T) {
	parser := streaming.NewJSONParser()
	assert.Equal(t, "json", parser.Format())
}

func TestJSONParser_Parse_HandlesValidJSON(t *testing.T) {
	parser := streaming.NewJSONParser()
	jsonData := `{"name": "John", "age": 30}`
	reader := strings.NewReader(jsonData)

	tokens := 0
	err := parser.Parse(context.Background(), reader, func(token streaming.Token) error {
		tokens++
		assert.NotNil(t, token)
		assert.NotEmpty(t, token.Type())
		return nil
	})

	assert.NoError(t, err)
	assert.Equal(t, 1, tokens) // One JSON object
}

func TestJSONParser_Parse_HandlesLargeJSON(t *testing.T) {
	parser := streaming.NewJSONParser()

	// Create array with multiple JSON objects
	var buf bytes.Buffer
	buf.WriteString(`{"id":1,"name":"test","value":123.45}`)
	for i := 0; i < 100; i++ {
		buf.WriteString(`
{"id":1,"name":"test","value":123.45}`)
	}

	tokens := 0
	err := parser.Parse(context.Background(), bytes.NewReader(buf.Bytes()), func(token streaming.Token) error {
		tokens++
		return nil
	})

	assert.NoError(t, err)
	assert.Greater(t, tokens, 0)

	stats := parser.GetStats()
	assert.Greater(t, stats.BytesRead, int64(0))
	assert.Less(t, stats.PeakMemory, int64(200*1024*1024)) // Should be <200MB
}

func TestJSONParser_Parse_ContextCancellation(t *testing.T) {
	parser := streaming.NewJSONParser()
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	reader := strings.NewReader(`{"test": "data"}`)
	err := parser.Parse(ctx, reader, func(token streaming.Token) error {
		return nil
	})

	assert.Error(t, err)
	assert.Equal(t, context.Canceled, err)
}

// XML Parser Tests
func TestXMLParser_Format_ReturnsXML(t *testing.T) {
	parser := streaming.NewXMLParser()
	assert.Equal(t, "xml", parser.Format())
}

func TestXMLParser_Parse_HandlesValidXML(t *testing.T) {
	parser := streaming.NewXMLParser()
	xmlData := `<root><name>John</name><age>30</age></root>`
	reader := strings.NewReader(xmlData)

	tokens := 0
	err := parser.Parse(context.Background(), reader, func(token streaming.Token) error {
		tokens++
		assert.NotNil(t, token)
		return nil
	})

	assert.NoError(t, err)
	assert.Greater(t, tokens, 0)
}

func TestXMLParser_Parse_HandlesLargeXML(t *testing.T) {
	parser := streaming.NewXMLParser()

	var buf bytes.Buffer
	buf.WriteString("<root>")
	for i := 0; i < 10000; i++ {
		buf.WriteString(`<item><id>1</id><value>123</value></item>`)
	}
	buf.WriteString("</root>")

	tokens := 0
	err := parser.Parse(context.Background(), bytes.NewReader(buf.Bytes()), func(token streaming.Token) error {
		tokens++
		return nil
	})

	assert.NoError(t, err)
	assert.Greater(t, tokens, 0)
}

// CSV Parser Tests
func TestCSVParser_Format_ReturnsCSV(t *testing.T) {
	parser := streaming.NewCSVParser(true)
	assert.Equal(t, "csv", parser.Format())
}

func TestCSVParser_Parse_HandlesValidCSV(t *testing.T) {
	parser := streaming.NewCSVParser(true)
	csvData := `name,age
John,30
Jane,25`
	reader := strings.NewReader(csvData)

	tokens := 0
	err := parser.Parse(context.Background(), reader, func(token streaming.Token) error {
		tokens++
		assert.NotNil(t, token)
		assert.Equal(t, "row", token.Type())
		return nil
	})

	assert.NoError(t, err)
	assert.Equal(t, 3, tokens) // header + 2 rows
}

func TestCSVParser_Parse_HandlesLargeCSV(t *testing.T) {
	parser := streaming.NewCSVParser(true)

	var buf bytes.Buffer
	buf.WriteString("id,name,value\n")
	for i := 0; i < 100000; i++ {
		buf.WriteString("1,test,123\n")
	}

	tokens := 0
	err := parser.Parse(context.Background(), bytes.NewReader(buf.Bytes()), func(token streaming.Token) error {
		tokens++
		return nil
	})

	assert.NoError(t, err)
	assert.Greater(t, tokens, 0)

	stats := parser.GetStats()
	assert.Less(t, stats.PeakMemory, int64(200*1024*1024)) // Should be <200MB
}

// Integration Tests
func TestStreamParsers_AllImplementInterface(t *testing.T) {
	var _ streaming.Parser = streaming.NewJSONParser()
	var _ streaming.Parser = streaming.NewXMLParser()
	var _ streaming.Parser = streaming.NewCSVParser(true)
}

func TestStreamTokens_AllImplementInterface(t *testing.T) {
	var _ streaming.Token = &streaming.JSONToken{}
	var _ streaming.Token = &streaming.XMLToken{}
	var _ streaming.Token = &streaming.CSVToken{}
}

func TestStreamParsers_HandleErrors(t *testing.T) {
	tests := []struct {
		name   string
		parser streaming.Parser
		data   string
		valid  bool
	}{
		{"JSON parser with invalid JSON", streaming.NewJSONParser(), `{"key": ]`, false},
		{"XML parser with invalid XML", streaming.NewXMLParser(), `<unclosed`, false},
		{"CSV parser with valid CSV", streaming.NewCSVParser(true), `a,b,c
1,2,3`, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reader := strings.NewReader(tt.data)
			err := tt.parser.Parse(context.Background(), reader, func(token streaming.Token) error {
				return nil
			})

			if tt.valid {
				assert.NoError(t, err)
			} else {
				assert.Error(t, err)
			}
		})
	}
}

// Benchmark Tests
func BenchmarkJSONParser_1MB(b *testing.B) {
	var buf bytes.Buffer
	for i := 0; i < 1000; i++ {
		buf.WriteString(`{"id":1,"name":"test","value":123.45}
`)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		parser := streaming.NewJSONParser()
		_ = parser.Parse(context.Background(), bytes.NewReader(buf.Bytes()), func(token streaming.Token) error {
			return nil
		})
	}
}

func BenchmarkCSVParser_1MB(b *testing.B) {
	var buf bytes.Buffer
	buf.WriteString("id,name,value\n")
	for i := 0; i < 10000; i++ {
		buf.WriteString("1,test,123\n")
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		parser := streaming.NewCSVParser(true)
		_ = parser.Parse(context.Background(), bytes.NewReader(buf.Bytes()), func(token streaming.Token) error {
			return nil
		})
	}
}
