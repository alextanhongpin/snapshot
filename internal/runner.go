package internal

import (
	"cmp"
	"fmt"
	"os"
	"strconv"

	"golang.org/x/tools/txtar"
)

type Appender[T any] interface {
	Append(curr T, cmp func(prev, curr T) error) error
}

// Codec is lossless, which means it can translate back
type Codec[T any] interface {
	Kind() string
	Encode(v T) ([]byte, error)
	Decode([]byte) (T, error)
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
	update, _ := strconv.ParseBool(os.Getenv("SNAPSHOT_UPDATE"))
	return &Config{
		Appender:  NewLog(),
		Registry:  NewRegistry(),
		Overwrite: update,
	}
}

func NewRunner(cfg *Config) *Runner {
	return &Runner{
		cfg: cmp.Or(cfg, DefaultConfig()),
	}
}

func (r *Runner) Run[T any](name string, v T, codec Codec[T]) error {
	b, err := codec.Encode(v)
	if err != nil {
		return fmt.Errorf("encoding: %w", err)
	}
	curr := txtar.File{
		Name: fmt.Sprintf("%s.%s", name, codec.Kind()),
		Data: b,
	}

	return r.cfg.Appender.Append(curr, func(prev, curr txtar.File) error {
		want, err := codec.Decode(prev.Data)
		if err != nil {
			return fmt.Errorf("decoding prev: %w", err)
		}
		got, err := codec.Decode(curr.Data)
		if err != nil {
			return fmt.Errorf("decoding curr: %w", err)
		}

		if err := r.compare().Compare(want, got); err != nil {
			return fmt.Errorf("comparing: %w", err)
		}
		return nil
	})
}

func (r *Runner) compare() Comparer {
	if r.cfg.Comparer != nil {
		return r.cfg.Comparer
	}
	return NewDiffComparer(&DiffConfig{
		Color:   true,
		Options: r.cfg.CmpOpts,
	})
}
