package v2

import (
	"bytes"
	"fmt"
)

var _ Codec = (*TextCodec)(nil)

type TextCodec struct {
	BaseCodec
}

func NewTextCodec(base BaseCodec) *TextCodec {
	return &TextCodec{
		BaseCodec: base,
	}
}

func (c *TextCodec) Encode(v any) ([]byte, error) {
	return c.Replace(fmt.Append(nil, v)), nil
}

func (c *TextCodec) Decode(b []byte) (any, error) {
	return c.Transform(string(bytes.TrimSpace(b)))
}

func (c *TextCodec) Kind() string {
	return "txt"
}
