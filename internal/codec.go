package internal

var _ MultiCodec = (*Codecs)(nil)

type Codecs map[string]Codec

func DefaultCodec() Codecs {
	return Codecs{
		"json":     NewJSONCodec(),
		"request":  NewRequestCodec(),
		"response": NewResponseCodec(),
		"struct":   NewStructCodec(),
		"text":     NewTextCodec(),
		"yaml":     NewYAMLCodec(),
	}
}

var extension = map[string]string{
	"json":     ".json",
	"request":  ".http",
	"response": ".http",
	"struct":   ".struct",
	"text":     ".txt",
	"yaml":     ".yaml",
}

func (c Codecs) Encode(kind string, v any) ([]byte, error) {
	return c[kind].Encode(v)
}

func (c Codecs) Decode(kind string, data []byte, v any) error {
	return c[kind].Decode(data, v)
}
