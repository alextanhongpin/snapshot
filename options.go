package snapshot

import (
	"io"
	"slices"

	"github.com/alextanhongpin/snapshot/internal"
)

var (
	NewComparer  = internal.NewComparer
	NewFormatter = internal.NewFormatter
	NewParser    = internal.NewParser
)

type options struct {
	comparer  comparer
	filter    filter
	formatter formatter
	masker    transformer
	parser    parser
	registry  *Registry
	writer    io.Writer

	// Options.
	artifact     bool
	color        bool
	filters      []string
	ignoreFields []string
	ignorePaths  []string
	ignored      map[string]bool
	kind         string
	mask         string
	maskFields   []string
	maskPaths    []string
	masked       map[string]bool
	name         string
	notify       func(name string, data string)
	update       bool
}

func NewOptions() *options {
	return &options{
		color:    true,
		kind:     "json",
		mask:     "[REDACTED]",
		registry: NewRegistry(),
	}
}

func (o *options) Clone() *options {
	return &options{
		comparer:  o.comparer,
		filter:    o.filter,
		formatter: o.formatter,
		masker:    o.masker,
		registry:  o.registry,
		writer:    o.writer,

		color:        o.color,
		filters:      slices.Clone(o.filters),
		ignoreFields: slices.Clone(o.ignoreFields),
		ignorePaths:  slices.Clone(o.ignorePaths),
		ignored:      o.ignored,
		mask:         o.mask,
		maskFields:   slices.Clone(o.maskFields),
		maskPaths:    slices.Clone(o.maskPaths),
		masked:       o.masked,
		name:         o.name,
		update:       o.update,
	}
}

func (o *options) Filter() filter {
	if o.filter != nil {
		return o.filter
	}

	f := internal.NewFilter()
	for i := 0; i < len(o.filters); i += 2 {
		f = f.Add(o.filters[i], o.filters[i+1])
	}

	return f
}

func (o *options) Registry() *Registry {
	return o.registry
}

func (o *options) Comparer() comparer {
	if o.comparer != nil {
		return o.comparer
	}

	return internal.NewComparer().
		IgnoreFields(o.ignoreFields...).
		IgnorePaths(o.ignorePaths...).
		Color(o.color).
		On(o.notify)
}

func (o *options) Formatter() formatter {
	if o.formatter != nil {
		return o.formatter
	}

	return internal.NewFormatter()
}

func (o *options) Parser() parser {
	if o.parser != nil {
		return o.parser
	}

	return internal.NewParser()
}

func (o *options) Transformer() transformer {
	if o.masker != nil {
		return o.masker
	}

	return internal.NewMasker().
		Fields(o.maskFields...).
		Mask(o.mask).
		On(o.notify).
		Paths(o.maskPaths...)
}

func (o *options) build() *options {
	opt := o.Clone()
	opt.comparer = opt.Comparer()
	opt.filter = opt.Filter()
	opt.formatter = opt.Formatter()
	opt.masker = opt.Transformer()
	opt.parser = opt.Parser()
	for _, p := range append(opt.maskFields, opt.maskPaths...) {
		if _, ok := opt.masked[p]; !ok {
			opt.masked[p] = false
		}
	}
	for _, p := range append(opt.ignoreFields, opt.ignorePaths...) {
		if _, ok := opt.ignored[p]; !ok {
			opt.ignored[p] = false
		}
	}
	return opt
}

func (o *options) apply(opts ...Options) *options {
	for _, opt := range opts {
		opt(o)
	}
	return o
}

type Options func(*options)

func WithUpdate(update bool) Options {
	return func(o *options) {
		o.update = update
	}
}

func WithKind(kind string) Options {
	return func(o *options) {
		o.kind = kind
	}
}

func WithFilters(filters ...string) Options {
	return func(o *options) {
		if len(filters)%2 != 0 {
			panic("invalid filters length")
		}

		o.filters = append(o.filters, filters...)
	}
}

func WithFormatter(f formatter) Options {
	return func(o *options) {
		o.formatter = f
	}
}

func WithComparer(c comparer) Options {
	return func(o *options) {
		o.comparer = c
	}
}

func WithParser(p parser) Options {
	return func(o *options) {
		o.parser = p
	}
}

func WithName(name string) Options {
	return func(o *options) {
		o.name = name
	}
}

func WithIgnoreFields(fields ...string) Options {
	return func(o *options) {
		o.ignoreFields = append(o.ignoreFields, fields...)
	}
}

func WithIgnorePaths(paths ...string) Options {
	return func(o *options) {
		o.ignorePaths = append(o.ignorePaths, paths...)
	}
}

func WithIgnored(ignored map[string]bool) Options {
	return func(o *options) {
		o.ignored = ignored
	}
}

func WithMaskFields(fields ...string) Options {
	return func(o *options) {
		o.maskFields = append(o.maskFields, fields...)
	}
}

func WithMaskPaths(paths ...string) Options {
	return func(o *options) {
		o.maskPaths = append(o.maskPaths, paths...)
	}
}

func WithMask(mask string) Options {
	return func(o *options) {
		o.mask = mask
	}
}

func WithMasked(masked map[string]bool) Options {
	return func(o *options) {
		o.masked = masked
	}
}

func WithColor(color bool) Options {
	return func(o *options) {
		o.color = color
	}
}

func WithOutput(w io.Writer) Options {
	return func(o *options) {
		o.writer = w
	}
}

func WithArtifact(artifact bool) Options {
	return func(o *options) {
		o.artifact = artifact
	}
}

func WithRegistry(registry *Registry) Options {
	return func(o *options) {
		o.registry = registry
	}
}
