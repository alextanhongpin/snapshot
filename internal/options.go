package internal

import (
	"flag"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
)

type options struct {
	comparer comparer
	encoder  encoder
	filter   filter
	set      *Set[string]
	masker   transformer
	registry *Registry
	writer   io.Writer

	// Options.
	artifactDir    string
	color          bool
	filters        []string
	ignorePatterns []string
	maskPatterns   []string
	maskValue      string
	name           string
	notify         func(key string)
	outputDir      string
	outputFile     string
	update         bool
}

func NewOptions() *options {
	set := NewSet[string]()
	var update bool
	{
		f := flag.Lookup("update")
		if f != nil {
			update, _ = strconv.ParseBool(f.Value.String())
		}
	}
	return &options{
		color:     true,
		set:       set,
		encoder:   new(JSONEncoder),
		maskValue: MaskValue,
		notify: func(key string) {
			set.Remove(key)
		},
		outputDir: "testdata",
		registry:  NewRegistry(),
		update:    update,
	}
}

func (o *options) Clone() *options {
	return &options{
		comparer: o.comparer,
		encoder:  o.encoder,
		filter:   o.filter,
		set:      o.set,
		masker:   o.masker,
		registry: o.registry,
		writer:   o.writer,

		artifactDir:    o.artifactDir,
		color:          o.color,
		filters:        slices.Clone(o.filters),
		ignorePatterns: slices.Clone(o.ignorePatterns),
		maskPatterns:   slices.Clone(o.maskPatterns),
		maskValue:      o.maskValue,
		name:           o.name,
		notify:         o.notify,
		outputDir:      o.outputDir,
		outputFile:     o.outputFile,
		update:         o.update,
	}
}

func (o *options) Filter() filter {
	if o.filter != nil {
		return o.filter
	}

	f := NewFilter()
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

	return NewComparer().
		Ignore(o.ignorePatterns...).
		Color(o.color).
		On(o.notify)
}

func (o *options) Encoder() encoder {
	return o.encoder
}

func (o *options) Transformer() transformer {
	if o.masker != nil {
		return o.masker
	}

	return NewMasker().
		Mask(o.maskPatterns...).
		MaskValue(o.maskValue).
		On(o.notify)
}

func (o *options) build() *options {
	opt := o.Clone()
	opt.comparer = opt.Comparer()
	opt.filter = opt.Filter()
	opt.masker = opt.Transformer()
	return opt
}

func (o *options) with(opts ...Options) *options {
	return o.Clone().apply(opts...)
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

func WithFilter(filters ...string) Options {
	return func(o *options) {
		if len(filters)%2 != 0 {
			panic("invalid filters length")
		}

		o.filters = append(o.filters, filters...)
	}
}

func WithComparer(c comparer) Options {
	return func(o *options) {
		o.comparer = c
	}
}

func WithEncoder(enc encoder) Options {
	return func(o *options) {
		o.encoder = enc
	}
}

func WithOutputDir(dir string) Options {
	return func(o *options) {
		o.outputDir = dir
	}
}

func WithOutputFile(name string) Options {
	return func(o *options) {
		o.outputFile = name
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
		for _, p := range patterns {
			o.set.Add(fmt.Sprintf("ignore/%s", p))
		}
		o.ignorePatterns = append(o.ignorePatterns, patterns...)
	}
}

func WithMask(patterns ...string) Options {
	mustValidatePatterns(patterns...)
	return func(o *options) {
		for _, p := range patterns {
			o.set.Add(fmt.Sprintf("mask/%s", p))
		}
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

func WithArtifactDir(artifactDir string) Options {
	return func(o *options) {
		o.artifactDir = artifactDir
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
