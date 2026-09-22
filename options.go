package snapshot

import (
	"net/http"
	"testing"

	"github.com/alextanhongpin/snapshot/internal"
)

var (
	Filter          = internal.WithRegexpReplacer
	Ignore          = internal.WithIgnore
	Mask            = internal.WithMask
	NewRegistry     = internal.NewRegistry
	Registry        = internal.WithRegistry
	Update          = internal.WithUpdate
	Comparer        = internal.WithComparer
	NewDiffComparer = internal.NewDiffComparer
	CmpOpts         = internal.WithCmpOpts
)

type DiffConfig = internal.DiffConfig
type DiffError = internal.DiffError
type Option = internal.Option
type DBTX = internal.DBTX

func RoundTrip(t *testing.T, rt http.RoundTripper, opts ...Option) http.RoundTripper {
	return New(t, opts...).RoundTrip(rt)
}

func HTTP(t *testing.T, next http.Handler, opts ...Option) http.Handler {
	return New(t, opts...).HTTP(next)
}
