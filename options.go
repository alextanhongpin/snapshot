package snapshot

import (
	"net/http"
	"testing"

	"github.com/alextanhongpin/snapshot/internal"
)

var (
	Filter      = internal.WithRegexpReplacer
	Ignore      = internal.WithIgnore
	Mask        = internal.WithMask
	NewRegistry = internal.NewRegistry
	Registry    = internal.WithRegistry
	Update      = internal.WithUpdate
)

type Option = internal.Option

type DiffError = internal.DiffError

type DBTX = internal.DBTX

func RoundTrip(t *testing.T, rt http.RoundTripper, opts ...Option) http.RoundTripper {
	return New(t, opts...).RoundTrip(rt)
}

func HTTP(t *testing.T, next http.Handler, opts ...Option) http.Handler {
	return New(t, opts...).HTTP(next)
}
