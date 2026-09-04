package v2

import "slices"

type BaseCodec struct {
	Replacers
	Transformers
}

func (b BaseCodec) Clone() BaseCodec {
	return BaseCodec{
		Replacers:    slices.Clone(b.Replacers),
		Transformers: slices.Clone(b.Transformers),
	}
}
