package internal

import (
	gocmp "cmp"

	"github.com/google/go-cmp/cmp"
)

type DiffConfig struct {
	Color bool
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
	if diff := cmp.Diff(want, got); diff != "" {
		return NewDiffError(diff, c.cfg.Color)
	}

	return nil
}
