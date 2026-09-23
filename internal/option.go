package internal

import (
	"slices"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"golang.org/x/tools/txtar"
)

type Config struct {
	Appender Appender[txtar.File]
	Comparer
	BaseCodec
	Registry  *Registry
	Overwrite bool
	CmpOpts   []cmp.Option
}

func (c *Config) Clone() *Config {
	return &Config{
		Appender:  c.Appender,
		Comparer:  c.Comparer,
		BaseCodec: c.BaseCodec.Clone(),
		Registry:  c.Registry,
		Overwrite: c.Overwrite,
	}
}

type Option func(*Config)

func WithRegistry(reg *Registry) Option {
	return func(c *Config) {
		c.Registry = reg
	}
}

func WithCmpOpts(opts ...cmp.Option) Option {
	return func(c *Config) {
		c.CmpOpts = opts
	}
}

func WithIgnoreMapEntries(fields ...string) Option {
	return func(c *Config) {
		c.CmpOpts = append(c.CmpOpts, cmpopts.IgnoreMapEntries(func(k string, v any) bool {
			return slices.Contains(fields, k)
		}))
	}
}

func WithIgnoreFields(v any, fields ...string) Option {
	return func(c *Config) {
		c.CmpOpts = append(c.CmpOpts, cmpopts.IgnoreFields(v, fields...))
	}
}

func WithUpdate(update bool) Option {
	return func(c *Config) {
		c.Overwrite = update
	}
}

func WithRegexpReplacer(pattern, replacement string) Option {
	return WithReplacer(NewRegexpReplacer(pattern, replacement))
}

func WithReplacer(replacer Replacer) Option {
	return func(c *Config) {
		c.Replacers = append(c.Replacers, replacer)
	}
}

func WithAppender(appender Appender[txtar.File]) Option {
	return func(c *Config) {
		c.Appender = appender
	}
}

func WithComparer(comparer Comparer) Option {
	return func(c *Config) {
		c.Comparer = comparer
	}
}
