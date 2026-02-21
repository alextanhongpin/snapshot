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

	ArtifactDir = internal.WithArtifactDir
	Color       = internal.WithColor
	Comparer    = internal.WithComparer
	Filters     = internal.WithFilters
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
	//KindYAML = internal.WithKind("yaml")
)

type Options = internal.Options

type DiffError = internal.DiffError

type DBTX = internal.DBTX
