package internal

import (
	"github.com/goccy/go-yaml"
)

var _ Codec = (*YAMLCodec)(nil)

type YAMLCodec struct {
}

func NewYAMLCodec() *YAMLCodec {
	return &YAMLCodec{}
}

func (c *YAMLCodec) Encode(v any) ([]byte, error) {
	return yaml.MarshalWithOptions(v, yaml.UseJSONMarshaler())
}

func (c *YAMLCodec) Decode(b []byte, v any) error {
	return yaml.UnmarshalWithOptions(b, v, yaml.UseJSONUnmarshaler(), yaml.Strict())
}

func (c *YAMLCodec) Ext() string {
	return ".yaml"
}
