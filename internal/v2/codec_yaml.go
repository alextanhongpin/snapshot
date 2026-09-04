package v2

import "go.yaml.in/yaml/v4"

var _ Codec = (*YAMLCodec)(nil)

type YAMLCodec struct {
}

func NewYAMLCodec() *YAMLCodec {
	return new(YAMLCodec)
}

func (e *YAMLCodec) Encode(v any) ([]byte, error) {
	return yaml.Marshal(v)
}

func (e *YAMLCodec) Decode(b []byte) (any, error) {
	var a any
	err := yaml.Unmarshal(b, &a)
	return a, err
}

func (e *YAMLCodec) Kind() string {
	return "yaml"
}
