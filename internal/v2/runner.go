package v2

import (
	"fmt"

	"golang.org/x/tools/txtar"
)

type Appender[T any] interface {
	Append(T) bool
	Next() (T, bool)
	All() []T
	Dirty() bool
	Valid() bool
}

type Codec interface {
	Kind() string
	Encode(v any) ([]byte, error)
	Decode([]byte) (any, error)
}

type Comparer interface {
	Compare(a, b any) error
}

type Replacer interface {
	Replace([]byte) []byte
}

type Transformer interface {
	Transform(v any) (any, error)
}

type Runner struct {
	*Config
}

func DefaultConfig() *Config {
	return &Config{
		Appender: NewLog[txtar.File](),
		Comparer: NewDiffComparer(nil),
	}

}
func NewRunner(opts ...Option) *Runner {
	cfg := DefaultConfig()
	for _, opt := range opts {
		opt(cfg)
	}
	return &Runner{
		Config: cfg,
	}
}

func (r *Runner) Archive() *txtar.Archive {
	return &txtar.Archive{
		Files: r.Appender.All(),
	}
}

func (r *Runner) RunFunc(name string, fn func() (any, error), codec Codec) func() error {
	return func() error {
		v, err := fn()
		if err != nil {
			return err
		}
		return r.Run(name, v, codec)
	}
}

func (r *Runner) Run(name string, v any, codec Codec) error {
	b, err := codec.Encode(v)
	if err != nil {
		return fmt.Errorf("encoding: %w", err)
	}
	curr := r.Replacer.Replace(b)

	if prev, ok := r.Appender.Next(); ok {
		got, err := codec.Decode(curr)
		if err != nil {
			return fmt.Errorf("decoding curr: %w", err)
		}
		got, err = r.Transformer.Transform(got)
		if err != nil {
			return fmt.Errorf("transforming curr: %w", err)
		}
		want, err := codec.Decode(prev.Data)
		if err != nil {
			return fmt.Errorf("decoding prev: %w", err)
		}
		want, err = r.Transformer.Transform(want)
		if err != nil {
			return fmt.Errorf("transforming prev: %w", err)
		}
		if err := r.Comparer.Compare(want, got); err != nil {
			return fmt.Errorf("comparing: %w", err)
		}
		return nil
	}
	r.Appender.Append(txtar.File{
		Name: name + "." + codec.Kind(),
		Data: curr,
	})

	return nil
}
