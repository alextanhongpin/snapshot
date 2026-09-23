package internal

import (
	"encoding/json/v2"
)

var _ Codec[any] = (*JSONCodec[any])(nil)

type JSONCodec[T any] struct {
	BaseCodec
}

func NewJSONCodec[T any]() *JSONCodec[T] {
	return &JSONCodec[T]{}
}

func (c *JSONCodec[T]) Encode(v T) ([]byte, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}

	b = c.Replace(b)
	return indentJSON(b)
}

func (c *JSONCodec[T]) Decode(b []byte) (T, error) {
	var t T
	err := json.Unmarshal(b, &t)
	return t, err
}

func (c *JSONCodec[T]) Kind() string {
	return "json"
}
