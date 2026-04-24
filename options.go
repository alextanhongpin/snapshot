package snapshot

import (
	"net/http"
	"testing"

	"github.com/alextanhongpin/snapshot/internal"
)

var (
	NewComparer = internal.NewComparer
	NewFilter   = internal.NewFilter
	NewMasker   = internal.NewMasker
	NewRegistry = internal.NewRegistry

	ArtifactDir = internal.WithArtifactDir
	Color       = internal.WithColor
	Comparer    = internal.WithComparer
	Encoder     = internal.WithEncoder
	Filter      = internal.WithFilter
	Ignore      = internal.WithIgnore
	Mask        = internal.WithMask
	MaskValue   = internal.WithMaskValue
	Name        = internal.WithName
	Namef       = internal.WithNamef
	Output      = internal.WithOutput
	OutputDir   = internal.WithOutputDir
	OutputFile  = internal.WithOutputFile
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

func HTTPFunc(t *testing.T, next http.HandlerFunc, opts ...Option) http.Handler {
	return New(t, opts...).HTTPFunc(next)
}
