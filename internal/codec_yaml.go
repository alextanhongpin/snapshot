package internal

import (
	"sigs.k8s.io/yaml"
)

var _ Codec = (*YAMLCodec)(nil)

type YAMLCodec struct {
}

func NewYAMLCodec() *YAMLCodec {
	return &YAMLCodec{}
}

func (c *YAMLCodec) Encode(v any) ([]byte, error) {
	return yaml.Marshal(v)
}

func (c *YAMLCodec) Decode(b []byte, v any) error {
	return yaml.UnmarshalStrict(b, v)
}

func (c *YAMLCodec) Ext() string {
	return ".yaml"
}
