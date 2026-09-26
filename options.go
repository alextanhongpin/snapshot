package snapshot

import (
	"net/http"
	"testing"

	"github.com/alextanhongpin/snapshot/internal"
)

var (
	CmpOpts          = internal.WithCmpOpts
	Codec            = internal.WithCodec
	DefaultCodec     = internal.DefaultCodec
	DefaultConfig    = internal.DefaultConfig
	Filter           = internal.WithRegexpReplacer
	IgnoreFields     = internal.WithIgnoreFields
	IgnoreInterfaces = internal.WithIgnoreInterfaces
	IgnoreMapEntries = internal.WithIgnoreMapEntries
	IgnoreTypes      = internal.WithIgnoreTypes
	SetAny           = internal.SetAny
	Update           = internal.WithUpdate
)

type (
	DBTX      = internal.DBTX
	DiffError = internal.DiffError
	Option    = internal.Option
	Request   = internal.Request
	Response  = internal.Response
)

func RoundTrip(t *testing.T, rt http.RoundTripper, opts ...Option) http.RoundTripper {
	return New(t, opts...).RoundTrip(rt)
}

func HTTP(t *testing.T, next http.Handler, opts ...Option) http.Handler {
	return New(t, opts...).HTTP(next)
}

func JSON(t *testing.T, v any, opts ...Option) {
	New(t, opts...).JSON(v)
}

func YAML(t *testing.T, v any, opts ...Option) {
	New(t, opts...).YAML(v)
}
