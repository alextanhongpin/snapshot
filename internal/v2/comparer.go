package v2

import (
	"github.com/google/go-cmp/cmp"
)

type DiffComparer struct {
	// TODO:
	color bool
}

func NewDiffComparer(cfg any) *DiffComparer {
	return &DiffComparer{}
}

func (c *DiffComparer) Compare(want, got any) error {
	if diff := cmp.Diff(want, got); diff != "" {
		return &DiffError{Message: diff}
	}

	return nil
}
