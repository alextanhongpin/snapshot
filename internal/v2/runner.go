package v2

import (
	"fmt"

	"golang.org/x/tools/txtar"
)

type Appender[T any] interface {
	Append(curr T, cmp func(prev, curr T) error) error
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
	cfg *Config
}

func DefaultConfig() *Config {
	return &Config{
		Appender: NewLog(),
		Comparer: NewDiffComparer(nil),
	}

}
func NewRunner(opts ...Option) *Runner {
	cfg := DefaultConfig()
	for _, opt := range opts {
		opt(cfg)
	}
	return &Runner{
		cfg: cfg,
	}
}

func (r *Runner) Run(name string, v any, codec Codec) error {
	b, err := r.encode(v, codec)
	if err != nil {
		return err
	}
	curr := txtar.File{
		Name: fmt.Sprintf("%s.%s", name, codec.Kind()),
		Data: b,
	}

	return r.cfg.Appender.Append(curr, func(prev, curr txtar.File) error {
		want, err := r.decode(prev.Data, codec)
		if err != nil {
			return err
		}
		got, err := r.decode(curr.Data, codec)
		if err != nil {
			return err
		}
		if err := r.cfg.Comparer.Compare(want, got); err != nil {
			return fmt.Errorf("comparing: %w", err)
		}
		return nil
	})
}

func (r *Runner) encode(v any, codec Codec) ([]byte, error) {
	b, err := codec.Encode(v)
	if err != nil {
		return nil, fmt.Errorf("encoding: %w", err)
	}
	return r.cfg.Replacer.Replace(b), nil
}

func (r *Runner) decode(b []byte, codec Codec) (any, error) {
	got, err := codec.Decode(b)
	if err != nil {
		return nil, fmt.Errorf("decoding curr: %w", err)
	}
	got, err = r.cfg.Transformer.Transform(got)
	if err != nil {
		return nil, fmt.Errorf("transforming curr: %w", err)
	}
	return got, nil
}
