package snapshot

import (
	"sync/atomic"
	"testing"

	"github.com/alextanhongpin/snapshot/internal"
)

var options atomic.Pointer[[]Option]

func init() {
	options.Store(&[]Option{})
}

type T = internal.TestRunner

func New(t *testing.T, opts ...Option) *T {
	t.Helper()

	opts = append(opts, *options.Load()...)
	return internal.NewTestRunner(t, opts...)
}

func SetOptions(opts ...Option) {
	options.Store(&opts)
}
