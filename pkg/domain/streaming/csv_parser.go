// pkg/domain/streaming/csv_parser.go
package streaming

import (
	"context"
	"encoding/csv"
	"io"
	"sync/atomic"
)

// CSVToken represents a single CSV token (row or field)
type CSVToken struct {
	tokenType string
	value     any
	path      string
	size      int64
}

func (t *CSVToken) Type() string {
	return t.tokenType
}

func (t *CSVToken) Value() any {
	return t.value
}

func (t *CSVToken) Path() string {
	return t.path
}

func (t *CSVToken) Size() int64 {
	return t.size
}

// CSVParser parses CSV from a stream
type CSVParser struct {
	stats      MemoryStats
	hasHeaders bool
}

func NewCSVParser(hasHeaders bool) *CSVParser {
	return &CSVParser{
		hasHeaders: hasHeaders,
	}
}

func (p *CSVParser) Format() string {
	return "csv"
}

// Parse reads CSV stream line by line
func (p *CSVParser) Parse(ctx context.Context, reader io.Reader, handler TokenHandler) error {
	csvReader := csv.NewReader(reader)
	rowNum := 0

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		record, err := csvReader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}

		rowNum++

		// Convert record to token
		size := int64(0)
		for _, field := range record {
			size += int64(len(field))
		}

		t := &CSVToken{
			tokenType: "row",
			value:     record,
			path:      "",
			size:      size,
		}

		if err := handler(t); err != nil {
			return err
		}

		atomic.AddInt64(&p.stats.TokensProcessed, 1)
		atomic.AddInt64(&p.stats.BytesRead, size)

		if size > p.stats.MaxTokenSize {
			atomic.StoreInt64(&p.stats.MaxTokenSize, size)
		}
	}

	return nil
}

func (p *CSVParser) GetStats() MemoryStats {
	return p.stats
}
