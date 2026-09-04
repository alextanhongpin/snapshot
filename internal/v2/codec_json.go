package v2

import (
	"encoding/json"
)

var _ Codec = (*JSONCodec)(nil)

type JSONCodec struct {
	BaseCodec
}

func NewJSONCodec(base BaseCodec) *JSONCodec {
	return &JSONCodec{
		BaseCodec: base,
	}
}

func (c *JSONCodec) Encode(v any) ([]byte, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}

	b = c.Replace(b)
	return indentJSON(b)
}

func (c *JSONCodec) Decode(b []byte) (any, error) {
	var a any
	err := json.Unmarshal(b, &a)
	if err != nil {
		return nil, err
	}
	return c.Transform(a)
}

func (c *JSONCodec) Kind() string {
	return "json"
}
