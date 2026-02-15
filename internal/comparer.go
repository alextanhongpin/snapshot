package internal

import (
	"fmt"

	"github.com/google/go-cmp/cmp"
)

type Comparer struct {
	CmpOpts cmp.Options
}

type ComparerOptions func(*Comparer)

func WithCmpOpts(options cmp.Options) ComparerOptions {
	return func(c *Comparer) {
		c.CmpOpts = options
	}
}

func NewComparer(opts ...ComparerOptions) *Comparer {
	return new(Comparer).Apply(opts...)
}

func (c *Comparer) Apply(opts ...ComparerOptions) *Comparer {
	for _, o := range opts {
		o(c)
	}
	return c
}

func (c *Comparer) Compare(want, got any) error {
	diff := cmp.Diff(want, got, c.CmpOpts...)
	if diff != "" {
		return fmt.Errorf("-want/+got:\n%s", diff)
	}

	return nil
}
