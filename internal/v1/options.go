package internal

import (
	"flag"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
)

type validOptions interface {
	Comparer() comparer
	Encoder() encoder
	Filter() filter
	Masker() transformer
	Name() string
	Writer() io.Writer
}

type Options struct {
	comparer comparer
	encoder  encoder
	filter   filter
	set      *Set[string]
	masker   transformer
	registry *Registry
	writer   io.Writer

	// Option.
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

func NewOptions() *Options {
	set := NewSet[string]()
	var update bool
	{
		f := flag.Lookup("update")
		if f != nil {
			update, _ = strconv.ParseBool(f.Value.String())
		}
	}
	return &Options{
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

func (o *Options) Clone() *Options {
	return &Options{
		comparer: o.comparer,
		encoder:  o.encoder,
		filter:   o.filter,
		masker:   o.masker,
		registry: o.registry,
		set:      o.set,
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

func (o *Options) Name() string {
	return o.name
}
func (o *Options) Encoder() encoder {
	return o.encoder
}

func (o *Options) Filter() filter {
	if o.filter != nil {
		return o.filter
	}

	f := NewFilter()
	for i := 0; i < len(o.filters); i += 2 {
		f = f.Add(o.filters[i], o.filters[i+1])
	}

	return f
}

func (o *Options) Registry() *Registry {
	return o.registry
}

func (o *Options) Writer() io.Writer {
	return o.writer
}

func (o *Options) Comparer() comparer {
	if o.comparer != nil {
		return o.comparer
	}

	return NewComparer().
		Ignore(o.ignorePatterns...).
		Color(o.color).
		On(o.notify)
}

func (o *Options) Masker() transformer {
	if o.masker != nil {
		return o.masker
	}

	return NewMasker().
		Mask(o.maskPatterns...).
		MaskValue(o.maskValue).
		On(o.notify)
}

func (o *Options) with(opts ...Option) *Options {
	return o.Clone().apply(opts...)
}

func (o *Options) apply(opts ...Option) *Options {
	for _, opt := range opts {
		opt(o)
	}
	return o
}

type Option func(*Options)

func WithUpdate(update bool) Option {
	return func(o *Options) {
		o.update = update
	}
}

func WithFilter(filters ...string) Option {
	return func(o *Options) {
		if len(filters)%2 != 0 {
			panic("invalid filters length")
		}

		o.filters = append(o.filters, filters...)
	}
}

func WithComparer(c comparer) Option {
	return func(o *Options) {
		o.comparer = c
	}
}

func WithEncoder(enc encoder) Option {
	return func(o *Options) {
		o.encoder = enc
	}
}

func WithOutputDir(dir string) Option {
	return func(o *Options) {
		o.outputDir = dir
	}
}

func WithOutputFile(name string) Option {
	return func(o *Options) {
		o.outputFile = name
	}
}

func WithNamef(name string, args ...any) Option {
	return func(o *Options) {
		o.name = fmt.Sprintf(name, args...)
	}
}

func WithName(name string) Option {
	return func(o *Options) {
		o.name = name
	}
}

func WithIgnore(patterns ...string) Option {
	mustValidatePatterns(patterns...)
	return func(o *Options) {
		for _, p := range patterns {
			o.set.Add(fmt.Sprintf("ignore/%s", p))
		}
		o.ignorePatterns = append(o.ignorePatterns, patterns...)
	}
}

func WithMask(patterns ...string) Option {
	mustValidatePatterns(patterns...)
	return func(o *Options) {
		for _, p := range patterns {
			o.set.Add(fmt.Sprintf("mask/%s", p))
		}
		o.maskPatterns = append(o.maskPatterns, patterns...)
	}
}

func WithMaskValue(maskValue string) Option {
	return func(o *Options) {
		o.maskValue = maskValue
	}
}

func WithColor(color bool) Option {
	return func(o *Options) {
		o.color = color
	}
}

func WithOutput(w io.Writer) Option {
	return func(o *Options) {
		o.writer = w
	}
}

func WithArtifactDir(artifactDir string) Option {
	return func(o *Options) {
		o.artifactDir = artifactDir
	}
}

func WithRegistry(registry *Registry) Option {
	return func(o *Options) {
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
