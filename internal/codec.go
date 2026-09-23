package internal

import "slices"

type BaseCodec struct {
	Replacers
}

func (b BaseCodec) Clone() BaseCodec {
	return BaseCodec{
		Replacers: slices.Clone(b.Replacers),
	}
}
