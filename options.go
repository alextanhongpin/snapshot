package snapshot

import (
	"net/http"
	"testing"

	"github.com/alextanhongpin/snapshot/internal"
)

var (
	CmpOpts          = internal.WithCmpOpts
	Comparer         = internal.WithComparer
	Filter           = internal.WithRegexpReplacer
	IgnoreFields     = internal.WithIgnoreFields
	IgnoreMapEntries = internal.WithIgnoreMapEntries
	NewDiffComparer  = internal.NewDiffComparer
	Update           = internal.WithUpdate
	DefaultConfig    = internal.DefaultConfig
)

type (
	DBTX       = internal.DBTX
	DiffConfig = internal.DiffConfig
	DiffError  = internal.DiffError
	Option     = internal.Option
	Request    = internal.Request
	Response   = internal.Response
)

func RoundTrip(t *testing.T, rt http.RoundTripper, opts ...Option) http.RoundTripper {
	return New(t, opts...).RoundTrip(rt)
}

func HTTP(t *testing.T, next http.Handler, opts ...Option) http.Handler {
	return New(t, opts...).HTTP(next)
}
