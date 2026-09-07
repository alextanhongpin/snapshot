package internal

import (
	"golang.org/x/tools/txtar"
)

type Config struct {
	Appender Appender[txtar.File]
	Comparer
	BaseCodec
	Registry  *Registry
	Overwrite bool
}

func (c *Config) Clone() *Config {
	return &Config{
		Appender:  c.Appender,
		Comparer:  c.Comparer,
		BaseCodec: c.BaseCodec.Clone(),
		Registry:  c.Registry,
	}
}

type Option func(*Config)

func WithRegistry(reg *Registry) Option {
	return func(c *Config) {
		c.Registry = reg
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
