package internal

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
)

var _ Codec = (*JSONCodec)(nil)

type JSONCodec struct {
}

func NewJSONCodec() *JSONCodec {
	return &JSONCodec{}
}

func (c *JSONCodec) Encode(v any) ([]byte, error) {
	return json.Marshal(v, jsontext.WithIndent("  "))
}

func (c *JSONCodec) Decode(b []byte, v any) error {
	return json.Unmarshal(b, v, json.RejectUnknownMembers(true))
}

func (c *JSONCodec) Ext() string {
	return ".json"
}
