package v2

import "golang.org/x/tools/txtar"

type Config struct {
	Appender Appender[txtar.File]
	Comparer
	BaseCodec
}

type Option func(*Config)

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
