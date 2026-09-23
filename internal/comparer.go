package internal

import (
	gocmp "cmp"
	"reflect"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
)

type DiffConfig struct {
	Color         bool
	Options       []cmp.Option
	OptionsByType map[reflect.Type][]cmp.Option
}

func DefaultDiffConfig() *DiffConfig {
	return &DiffConfig{
		Color: true,
	}
}

type DiffComparer struct {
	cfg *DiffConfig
}

func NewDiffComparer(cfg *DiffConfig) *DiffComparer {
	return &DiffComparer{
		cfg: gocmp.Or(cfg, DefaultDiffConfig()),
	}
}

func (c *DiffComparer) Compare(want, got any) error {
	opts := c.cfg.Options
	opts = append(opts, c.cfg.OptionsByType[reflect.TypeOf(want)]...)
	opts = append(opts,
		cmpopts.IgnoreFields(Request{}, "r"),
		cmpopts.IgnoreFields(Response{}, "w"),
	)
	if diff := cmp.Diff(want, got, opts...); diff != "" {
		return NewDiffError(diff, c.cfg.Color)
	}

	return nil
}
