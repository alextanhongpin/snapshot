package internal

import (
	"slices"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"golang.org/x/tools/txtar"
)

type Option func(*Config)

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

func WithIgnoreTypes(types ...any) Option {
	return func(c *Config) {
		c.CmpOpts = append(c.CmpOpts, cmpopts.IgnoreTypes(types...))
	}
}

func WithIgnoreInterfaces(interfaces ...any) Option {
	return func(c *Config) {
		for _, inf := range interfaces {
			c.CmpOpts = append(c.CmpOpts, cmpopts.IgnoreInterfaces(inf))
		}
	}
}

func WithUpdate(update bool) Option {
	return func(c *Config) {
		c.Update = update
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

func WithStore(store Store[txtar.File]) Option {
	return func(c *Config) {
		c.Store = store
	}
}

func WithComparer(comparer Comparer) Option {
	return func(c *Config) {
		c.Comparer = comparer
	}
}
