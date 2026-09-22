package internal

import (
	"flag"
	"os"
	"strconv"

	"github.com/google/go-cmp/cmp"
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
	update, _ := strconv.ParseBool(os.Getenv("SNAPSHOT_UPDATE"))
	if !update {
		f := flag.Lookup("snapshot.update")
		if f != nil && f.Value != nil {
			if getter, ok := f.Value.(flag.Getter); ok {
				update, _ = getter.Get().(bool)
			}
		}
	}

	return &Config{
		Appender:  c.Appender,
		Comparer:  c.Comparer,
		BaseCodec: c.BaseCodec.Clone(),
		Registry:  c.Registry,
		Overwrite: update,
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

func WithIgnore(fields ...string) Option {
	return func(c *Config) {
		c.Transformers = append(c.Transformers, Ignore(fields))
	}
}

func WithMask(fields ...string) Option {
	return func(c *Config) {
		c.Replacers = append(c.Replacers, Mask(fields))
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
