package internal

import (
	//"github.com/goccy/go-yaml"

	"go.yaml.in/yaml/v4"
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
	return yaml.Load(b, v, yaml.WithKnownFields())
}

func (c *YAMLCodec) Ext() string {
	return ".yaml"
}
