package evaltest

import (
	"io"

	"github.com/goccy/go-yaml"
)

type codec interface {
	NewEncoder(w io.Writer) encoder
	NewDecoder(r io.Reader) decoder
}

type encoder interface {
	Encode(v any) error
}

type decoder interface {
	Decode(v any) error
}

var _ codec = (*YAMLCodec)(nil)

type YAMLCodec struct {
	DecodeOptions []yaml.DecodeOption
	EncodeOptions []yaml.EncodeOption
}

func NewYAMLCodec() *YAMLCodec {
	return &YAMLCodec{
		EncodeOptions: []yaml.EncodeOption{
			yaml.IndentSequence(true),
			yaml.UseLiteralStyleIfMultiline(true),
		},
		DecodeOptions: []yaml.DecodeOption{
			yaml.ReferenceDirs(rootDir),
			yaml.DisallowUnknownField(),
		},
	}
}

func (c *YAMLCodec) NewEncoder(w io.Writer) encoder {
	return yaml.NewEncoder(w, c.EncodeOptions...)
}

func (c *YAMLCodec) NewDecoder(r io.Reader) decoder {
	return yaml.NewDecoder(r, c.DecodeOptions...)
}
