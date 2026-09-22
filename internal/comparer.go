package internal

import (
	gocmp "cmp"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
)

type DiffConfig struct {
	Color   bool
	Options []cmp.Option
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
	opts := append(c.cfg.Options,
		cmpopts.IgnoreUnexported(),
		cmpopts.IgnoreFields(Request{}, "parse", "r"),
		cmpopts.IgnoreFields(Response{}, "parse", "w"),
	)
	if diff := cmp.Diff(want, got, opts...); diff != "" {
		return NewDiffError(diff, c.cfg.Color)
	}

	return nil
}
