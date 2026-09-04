package v2

import "golang.org/x/tools/txtar"

type Config struct {
	Appender    Appender[txtar.File]
	Comparer    Comparer
	Transformer Transformers
	Replacer    Replacers
}

type Option func(*Config)

func WithIgnore(fields ...string) Option {
	return func(c *Config) {
		c.Transformer = append(c.Transformer, Ignore(fields))
	}
}

func WithMask(fields ...string) Option {
	return func(c *Config) {
		c.Replacer = append(c.Replacer, Mask(fields))
	}
}

func WithRegexpReplacer(pattern, replacement string) Option {
	return func(c *Config) {
		c.Replacer = append(c.Replacer, NewRegexpReplacer(pattern, replacement))
	}
}

func WithAppender(appender Appender[txtar.File]) Option {
	return func(c *Config) {
		c.Appender = appender
	}
}
