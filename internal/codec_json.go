package internal

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
)

var _ Codec[any] = (*JSONCodec[any])(nil)

type JSONCodec[T any] struct {
}

func NewJSONCodec[T any]() *JSONCodec[T] {
	return &JSONCodec[T]{}
}

func (c *JSONCodec[T]) Encode(v T) ([]byte, error) {
	return json.Marshal(v, jsontext.WithIndent("  "))
}

func (c *JSONCodec[T]) Decode(b []byte) (T, error) {
	var t T
	err := json.Unmarshal(b, &t, json.RejectUnknownMembers(true))
	return t, err
}

func (c *JSONCodec[T]) Kind() string {
	return "json"
}
