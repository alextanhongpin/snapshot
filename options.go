package snapshot

import (
	"net/http"
	"testing"

	"github.com/alextanhongpin/snapshot/internal"
)

var (
	NewComparer  = internal.NewComparer
	NewFilter    = internal.NewFilter
	NewFormatter = internal.NewFormatter
	NewMasker    = internal.NewMasker
	NewParser    = internal.NewParser
	NewRegistry  = internal.NewRegistry

	ArtifactDir = internal.WithArtifactDir
	Color       = internal.WithColor
	Comparer    = internal.WithComparer
	Filter      = internal.WithFilter
	Formatter   = internal.WithFormatter
	Ignore      = internal.WithIgnore
	Kind        = internal.WithKind
	Mask        = internal.WithMask
	MaskValue   = internal.WithMaskValue
	Name        = internal.WithName
	Output      = internal.WithOutput
	OutputDir   = internal.WithOutputDir
	OutputFile  = internal.WithOutputFile
	Parser      = internal.WithParser
	Registry    = internal.WithRegistry
	Update      = internal.WithUpdate

	YAML = internal.WithKind(internal.KindYAML)
	JSON = internal.WithKind(internal.KindJSON)
)

type Options = internal.Options

type DiffError = internal.DiffError

type DBTX = internal.DBTX

func RoundTrip(t *testing.T, rt http.RoundTripper, opts ...Options) http.RoundTripper {
	return New(t).RoundTrip(rt, opts...)
}

func HTTP(t *testing.T, next http.Handler, opts ...Options) http.Handler {
	return New(t).HTTP(next, opts...)
}

func HTTPFunc(t *testing.T, next http.HandlerFunc, opts ...Options) http.Handler {
	return New(t).HTTPFunc(next, opts...)
}
