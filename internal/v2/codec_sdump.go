package v2

import (
	"bytes"
)

var _ Codec = (*StructCodec)(nil)

type StructCodec struct {
}

func NewStructCodec() *StructCodec {
	return new(StructCodec)
}

func (e *StructCodec) Encode(v any) ([]byte, error) {
	b := new(bytes.Buffer)
	FPrettyPrint(b, v)
	return b.Bytes(), nil
}

func (e *StructCodec) Decode(b []byte) (any, error) {
	return string(bytes.TrimSpace(b)), nil
}

func (e *StructCodec) Kind() string {
	return "struct"
}
