package internal

import (
	"github.com/goccy/go-yaml"
)

var _ Codec[any] = (*YAMLCodec[any])(nil)

type YAMLCodec[T any] struct {
	BaseCodec
}

func NewYAMLCodec[T any]() *YAMLCodec[T] {
	return &YAMLCodec[T]{}
}

func (c *YAMLCodec[T]) Encode(v T) ([]byte, error) {
	b, err := yaml.MarshalWithOptions(v, yaml.UseJSONMarshaler())
	if err != nil {
		return nil, err
	}
	return c.Replace(b), nil
}

func (c *YAMLCodec[T]) Decode(b []byte) (T, error) {
	var t T
	err := yaml.UnmarshalWithOptions(b, &t, yaml.UseJSONUnmarshaler())
	return t, err
}

func (c *YAMLCodec[T]) Kind() string {
	return "yaml"
}
