package v2

import (
	"encoding/json"
)

var _ Codec = (*JSONCodec)(nil)

type JSONCodec struct {
}

func NewJSONCodec() *JSONCodec {
	return new(JSONCodec)
}

func (e *JSONCodec) Encode(v any) ([]byte, error) {
	return json.MarshalIndent(v, "", "  ")
}

func (e *JSONCodec) Decode(b []byte) (any, error) {
	var a any
	err := json.Unmarshal(b, &a)
	return a, err
}

func (e *JSONCodec) Kind() string {
	return "json"
}
