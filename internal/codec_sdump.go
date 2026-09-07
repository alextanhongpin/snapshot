package internal

import (
	"bytes"
)

var _ Codec = (*StructCodec)(nil)

type StructCodec struct {
	BaseCodec
}

func NewStructCodec() *StructCodec {
	return &StructCodec{}
}

func (c *StructCodec) Encode(v any) ([]byte, error) {
	b := new(bytes.Buffer)
	FPrettyPrint(b, v)
	return c.Replace(b.Bytes()), nil
}

func (c *StructCodec) Decode(b []byte) (any, error) {
	return c.Transform(string(bytes.TrimSpace(b)))
}

func (c *StructCodec) Kind() string {
	return "struct"
}
