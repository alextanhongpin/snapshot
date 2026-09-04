package v2

import (
	"bytes"
	"fmt"
)

var _ Codec = (*TextCodec)(nil)

type TextCodec struct {
}

func NewTextCodec() *TextCodec {
	return new(TextCodec)
}

func (e *TextCodec) Encode(v any) ([]byte, error) {
	return fmt.Append(nil, v), nil
}

func (e *TextCodec) Decode(b []byte) (any, error) {
	return string(bytes.TrimSpace(b)), nil
}

func (e *TextCodec) Kind() string {
	return "txt"
}
