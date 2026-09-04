package v2

import (
	"bytes"
)

var _ Codec = (*StructCodec)(nil)

type StructCodec struct {
	BaseCodec
}

func NewStructCodec(base BaseCodec) *StructCodec {
	return &StructCodec{
		BaseCodec: base,
	}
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
