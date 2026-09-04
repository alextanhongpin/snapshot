package v2

import (
	"encoding/json"

	"github.com/goccy/go-yaml"
)

var _ Codec = (*YAMLCodec)(nil)

type YAMLCodec struct {
	BaseCodec
}

func NewYAMLCodec(base BaseCodec) *YAMLCodec {
	return &YAMLCodec{
		BaseCodec: base,
	}
}

func (c *YAMLCodec) Encode(v any) ([]byte, error) {
	b, err := yaml.MarshalWithOptions(v, yaml.UseJSONMarshaler())
	if err != nil {
		return nil, err
	}
	a, err := c.Decode(b)
	if err != nil {
		return nil, err
	}
	b, err = json.Marshal(a)
	if err != nil {
		return nil, err
	}
	b = c.Replace(b)

	d, err := c.Decode(b)
	if err != nil {
		return nil, err
	}

	return yaml.MarshalWithOptions(d, yaml.UseJSONMarshaler())
}

func (c *YAMLCodec) Decode(b []byte) (any, error) {
	var a any
	err := yaml.UnmarshalWithOptions(b, &a, yaml.UseJSONUnmarshaler())
	if err != nil {
		return nil, err
	}
	return c.Transform(a)
}

func (c *YAMLCodec) Kind() string {
	return "yaml"
}
