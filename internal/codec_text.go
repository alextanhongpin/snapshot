package internal

import (
	"bytes"
	"fmt"
)

var _ Codec[any] = (*TextCodec)(nil)

type TextCodec struct {
}

func NewTextCodec() *TextCodec {
	return &TextCodec{}
}

func (c *TextCodec) Encode(v any) ([]byte, error) {
	return fmt.Append(nil, v), nil
}

func (c *TextCodec) Decode(b []byte) (any, error) {
	return string(bytes.TrimSpace(b)), nil
}

func (c *TextCodec) Kind() string {
	return "txt"
}
