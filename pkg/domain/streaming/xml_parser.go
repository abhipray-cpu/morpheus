// pkg/domain/streaming/xml_parser.go
package streaming

import (
	"context"
	"encoding/xml"
	"io"
	"sync/atomic"
)

// XMLToken represents a single XML token
type XMLToken struct {
	tokenType string
	value     any
	path      string
	size      int64
}

func (t *XMLToken) Type() string {
	return t.tokenType
}

func (t *XMLToken) Value() any {
	return t.value
}

func (t *XMLToken) Path() string {
	return t.path
}

func (t *XMLToken) Size() int64 {
	return t.size
}

// XMLParser parses XML from a stream using token-based approach
type XMLParser struct {
	stats MemoryStats
}

func NewXMLParser() *XMLParser {
	return &XMLParser{}
}

func (p *XMLParser) Format() string {
	return "xml"
}

// Parse reads XML stream using xml.Decoder for efficient streaming
func (p *XMLParser) Parse(ctx context.Context, reader io.Reader, handler TokenHandler) error {
	decoder := xml.NewDecoder(reader)

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		token, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}

		var t Token
		switch tok := token.(type) {
		case xml.StartElement:
			t = &XMLToken{
				tokenType: "start_element",
				value:     tok.Name.Local,
				path:      "",
				size:      int64(len(tok.Name.Local)),
			}
		case xml.EndElement:
			t = &XMLToken{
				tokenType: "end_element",
				value:     tok.Name.Local,
				path:      "",
				size:      int64(len(tok.Name.Local)),
			}
		case xml.CharData:
			t = &XMLToken{
				tokenType: "char_data",
				value:     string(tok),
				path:      "",
				size:      int64(len(tok)),
			}
		default:
			continue
		}

		if err := handler(t); err != nil {
			return err
		}

		atomic.AddInt64(&p.stats.TokensProcessed, 1)
		atomic.AddInt64(&p.stats.BytesRead, t.Size())

		if t.Size() > p.stats.MaxTokenSize {
			atomic.StoreInt64(&p.stats.MaxTokenSize, t.Size())
		}
	}

	return nil
}

func (p *XMLParser) GetStats() MemoryStats {
	return p.stats
}
