// pkg/domain/streaming/json_parser.go
package streaming

import (
	"context"
	"encoding/json"
	"io"
	"sync/atomic"
)

// JSONToken represents a single JSON token
type JSONToken struct {
	tokenType string
	value     any
	path      string
	size      int64
}

func (t *JSONToken) Type() string {
	return t.tokenType
}

func (t *JSONToken) Value() any {
	return t.value
}

func (t *JSONToken) Path() string {
	return t.path
}

func (t *JSONToken) Size() int64 {
	return t.size
}

// JSONParser parses JSON from a stream using token-based approach
type JSONParser struct {
	stats MemoryStats
}

func NewJSONParser() *JSONParser {
	return &JSONParser{}
}

func (p *JSONParser) Format() string {
	return "json"
}

// Parse reads JSON stream and calls handler for each token
// Uses json.Decoder for streaming to avoid loading entire document
func (p *JSONParser) Parse(ctx context.Context, reader io.Reader, handler TokenHandler) error {
	decoder := json.NewDecoder(reader)
	decoder.UseNumber() // Use json.Number to preserve precision

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		// Decode single value
		var token any
		if err := decoder.Decode(&token); err != nil {
			if err == io.EOF {
				break
			}
			return err
		}

		// Calculate size
		size := calculateTokenSize(token)

		jt := &JSONToken{
			tokenType: getJSONTokenType(token),
			value:     token,
			path:      "",
			size:      size,
		}

		if err := handler(jt); err != nil {
			return err
		}

		atomic.AddInt64(&p.stats.TokensProcessed, 1)
		atomic.AddInt64(&p.stats.BytesRead, size)

		if size > p.stats.MaxTokenSize {
			atomic.StoreInt64(&p.stats.MaxTokenSize, size)
		}

		// Track peak memory
		if p.stats.BytesRead > p.stats.PeakMemory {
			atomic.StoreInt64(&p.stats.PeakMemory, p.stats.BytesRead)
		}
	}

	return nil
}

func (p *JSONParser) GetStats() MemoryStats {
	return p.stats
}

func calculateTokenSize(v any) int64 {
	switch val := v.(type) {
	case string:
		return int64(len(val))
	case map[string]any:
		size := int64(0)
		for k, v := range val {
			size += int64(len(k))
			size += calculateTokenSize(v)
		}
		return size
	case []any:
		size := int64(0)
		for _, item := range val {
			size += calculateTokenSize(item)
		}
		return size
	case float64, bool, nil:
		return 8
	default:
		return 16
	}
}

func getJSONTokenType(v any) string {
	switch v.(type) {
	case map[string]any:
		return "object"
	case []any:
		return "array"
	case string:
		return "string"
	case float64:
		return "number"
	case bool:
		return "boolean"
	case nil:
		return "null"
	default:
		return "unknown"
	}
}
