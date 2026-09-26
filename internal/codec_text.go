package internal

import (
	"bytes"
	"fmt"
)

var _ Codec = (*TextCodec)(nil)

type TextCodec struct {
}

func NewTextCodec() *TextCodec {
	return &TextCodec{}
}

func (c *TextCodec) Encode(v any) ([]byte, error) {
	return fmt.Append(nil, v), nil
}

func (c *TextCodec) Decode(b []byte, v any) error {
	return SetAny(v, string(bytes.TrimSpace(b)))
}

func (c *TextCodec) Ext() string {
	return ".txt"
}
