package snapshot

import (
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/alextanhongpin/snapshot/internal"
)

var (
	NewComparer  = internal.NewComparer
	NewFilter    = internal.NewFilter
	NewFormatter = internal.NewFormatter
	NewMasker    = internal.NewMasker
	NewParser    = internal.NewParser
)

type DiffError = internal.DiffError

type options struct {
	comparer  comparer
	filter    filter
	formatter formatter
	masker    transformer
	parser    parser
	registry  *Registry
	writer    io.Writer

	// Options.
	artifact       bool
	color          bool
	filters        []string
	ignorePatterns []string
	kind           string
	maskPatterns   []string
	maskValue      string
	name           string
	notify         func(name string, data string)
	update         bool
}

func NewOptions() *options {
	return &options{
		color:     true,
		kind:      "json",
		maskValue: internal.MaskValue,
		registry:  NewRegistry(),
	}
}

func (o *options) Clone() *options {
	return &options{
		comparer:  o.comparer,
		filter:    o.filter,
		formatter: o.formatter,
		masker:    o.masker,
		parser:    o.parser,
		registry:  o.registry,
		writer:    o.writer,

		artifact:       o.artifact,
		color:          o.color,
		filters:        slices.Clone(o.filters),
		ignorePatterns: slices.Clone(o.ignorePatterns),
		kind:           o.kind,
		maskPatterns:   slices.Clone(o.maskPatterns),
		maskValue:      o.maskValue,
		name:           o.name,
		notify:         o.notify,
		update:         o.update,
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
		Ignore(o.ignorePatterns...).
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
		Mask(o.maskPatterns...).
		MaskValue(o.maskValue).
		On(o.notify)
}

func (o *options) build() *options {
	opt := o.Clone()
	opt.comparer = opt.Comparer()
	opt.filter = opt.Filter()
	opt.formatter = opt.Formatter()
	opt.masker = opt.Transformer()
	opt.parser = opt.Parser()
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

func WithIgnore(patterns ...string) Options {
	mustValidatePatterns(patterns...)
	return func(o *options) {
		o.ignorePatterns = append(o.ignorePatterns, patterns...)
	}
}

func WithMask(patterns ...string) Options {
	mustValidatePatterns(patterns...)
	return func(o *options) {
		o.maskPatterns = append(o.maskPatterns, patterns...)
	}
}

func WithMaskValue(maskValue string) Options {
	return func(o *options) {
		o.maskValue = maskValue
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

func mustValidatePatterns(patterns ...string) {
	if err := validatePatterns(patterns...); err != nil {
		panic(err)
	}
}

func validatePatterns(patterns ...string) error {
	for _, p := range patterns {
		if strings.Contains(p, ".") && !strings.HasPrefix(p, "$.") {
			return fmt.Errorf("pattern must be relative basename, e.g. `field` or `arrayField[]` or absolute path, e.g. `$.base.path[]`")
		}
	}
	return nil
}
