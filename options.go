package snapshot

import (
	"net/http"
	"testing"

	v2 "github.com/alextanhongpin/snapshot/internal/v2"
)

var (
	Filter      = v2.WithRegexpReplacer
	Ignore      = v2.WithIgnore
	Mask        = v2.WithMask
	NewRegistry = v2.NewRegistry
	Registry    = v2.WithRegistry
	Update      = v2.WithUpdate
)

type Option = v2.Option

type DiffError = v2.DiffError

type DBTX = v2.DBTX

func RoundTrip(t *testing.T, rt http.RoundTripper, opts ...Option) http.RoundTripper {
	return New(t, opts...).RoundTrip(rt)
}

func HTTP(t *testing.T, next http.Handler, opts ...Option) http.Handler {
	return New(t, opts...).HTTP(next)
}
