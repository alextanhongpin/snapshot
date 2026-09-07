package snapshot

import (
	"testing"

	"github.com/alextanhongpin/snapshot/internal"
)

type T = internal.TestRunner

func New(t *testing.T, opts ...Option) *T {
	return internal.NewTestRunner(t, opts...)
}
