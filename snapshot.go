package snapshot

import (
	"testing"

	v2 "github.com/alextanhongpin/snapshot/internal/v2"
)

type T = v2.TestRunner

func New(t *testing.T, opts ...Option) *T {
	return v2.NewTestRunner(t, opts...)
}
