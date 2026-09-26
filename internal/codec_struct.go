package internal

import (
	"bytes"
)

var _ Codec = (*StructCodec)(nil)

type StructCodec struct {
}

func NewStructCodec() *StructCodec {
	return &StructCodec{}
}

func (c *StructCodec) Encode(v any) ([]byte, error) {
	b := new(bytes.Buffer)
	FPrettyPrint(b, v)
	return b.Bytes(), nil
}

func (c *StructCodec) Decode(b []byte, v any) error {
	return SetAny(v, &Typed[any]{
		// No schema or data since this is the original go representation.
		GoString: string(bytes.TrimSpace(b)),
	})
}

func (c *StructCodec) Ext() string {
	return ".struct"
}
