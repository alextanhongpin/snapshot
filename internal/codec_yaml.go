package internal

import (
	"github.com/goccy/go-yaml"
)

var _ Codec[any] = (*YAMLCodec[any])(nil)

type YAMLCodec[T any] struct {
}

func NewYAMLCodec[T any]() *YAMLCodec[T] {
	return &YAMLCodec[T]{}
}

func (c *YAMLCodec[T]) Encode(v T) ([]byte, error) {
	return yaml.MarshalWithOptions(v, yaml.UseJSONMarshaler())
}

func (c *YAMLCodec[T]) Decode(b []byte) (T, error) {
	var t T
	err := yaml.UnmarshalWithOptions(b, &t, yaml.UseJSONUnmarshaler(), yaml.Strict())
	return t, err
}

func (c *YAMLCodec[T]) Kind() string {
	return "yaml"
}
