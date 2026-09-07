package internal

import (
	"slices"

	"github.com/alextanhongpin/core/types/jsonb"
)

type Transformers []Transformer

func (ts Transformers) Transform(v any) (any, error) {
	var err error
	for _, t := range ts {
		v, err = t.Transform(v)
		if err != nil {
			return nil, err
		}
	}
	return v, nil
}

var _ Transformer = (Ignore)(nil)

type Ignore []string

func (is Ignore) Transform(v any) (any, error) {
	fields, paths := fieldsOrPaths(is)
	err := jsonb.Reviver(v, func(key jsonb.Path, value any) (any, error) {
		b, _ := key.Base()
		if slices.Contains(fields, b) || slices.Contains(paths, key.String()) {
			return nil, nil
		}
		return value, nil
	})
	return v, err
}
