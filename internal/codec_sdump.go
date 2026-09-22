package internal

import (
	"bytes"
)

var _ Codec[any] = (*StructCodec)(nil)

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
	return &Typed[any]{
		// No schema or data since this is the original go representation.
		GoString: string(bytes.TrimSpace(b)),
	}, nil
}

func (c *StructCodec) Kind() string {
	return "struct"
}
