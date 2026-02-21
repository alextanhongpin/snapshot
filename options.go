package snapshot

import (
	"github.com/alextanhongpin/snapshot/internal"
)

var (
	NewComparer  = internal.NewComparer
	NewFilter    = internal.NewFilter
	NewFormatter = internal.NewFormatter
	NewMasker    = internal.NewMasker
	NewParser    = internal.NewParser
	NewRegistry  = internal.NewRegistry

	// TODO: Remove the With...
	WithArtifactDir = internal.WithArtifactDir
	WithColor       = internal.WithColor
	WithComparer    = internal.WithComparer
	WithFilters     = internal.WithFilters
	WithFormatter   = internal.WithFormatter
	WithIgnore      = internal.WithIgnore
	WithKind        = internal.WithKind
	WithMask        = internal.WithMask
	WithMaskValue   = internal.WithMaskValue
	WithName        = internal.WithName
	WithOutput      = internal.WithOutput
	WithOutputDir   = internal.WithOutputDir
	WithOutputFile  = internal.WithOutputFile
	WithParser      = internal.WithParser
	WithRegistry    = internal.WithRegistry
	WithUpdate      = internal.WithUpdate
)

type Options = internal.Options

type DiffError = internal.DiffError
