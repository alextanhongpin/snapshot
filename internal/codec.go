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

func (c Codecs) Encode(kind string, v any) ([]byte, error) {
	return c[kind].Encode(v)
}

func (c Codecs) Decode(kind string, data []byte, v any) error {
	return c[kind].Decode(data, v)
}

func (c Codecs) Ext(kind string) string {
	return c[kind].Ext()
}
