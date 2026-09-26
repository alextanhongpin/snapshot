package internal

import (
	"fmt"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
)

type Codec interface {
	Encode(v any) ([]byte, error)
	Decode([]byte, any) error
	Ext() string
}

type MultiCodec interface {
	Encode(kind string, v any) ([]byte, error)
	Decode(string, []byte, any) error
	Ext(string) string
}

type Store interface {
	Read() (Source, bool)
	Write(Source)
}

type Replacer interface {
	Replace([]byte) []byte
}

type Snapshot struct {
	Codec     MultiCodec
	Color     bool
	Options   []cmp.Option
	Replacers Replacers
	Store     Store
	Update    bool
}

func NewSnapshot(store Store, opts ...cmp.Option) *Snapshot {
	return &Snapshot{
		Codec: DefaultCodec(),
		Options: append(opts,
			cmpopts.IgnoreFields(Request{}, "r"), cmpopts.IgnoreFields(Response{}, "w")),
		Store: store,
	}
}

func (s *Snapshot) Snap[T any](name string, kind string, val T, opts ...cmp.Option) error {
	b, err := s.Codec.Encode(kind, val)
	if err != nil {
		return err
	}

	b = s.Replacers.Replace(b)
	source, ok := s.Store.Read()
	if !ok || s.Update {
		s.Store.Write(Source{Name: name + s.Codec.Ext(kind), Data: b})
		return nil
	}

	curr := Make[T]()
	prev := Make[T]()
	// This is needed because we cannot unmarshal to nil types.
	if isPtr[T]() {
		err = s.Codec.Decode(kind, b, curr)
	} else {
		err = s.Codec.Decode(kind, b, &curr)
	}
	if err != nil {
		return fmt.Errorf("decoding curr of type %T: %w", val, err)
	}
	if isPtr[T]() {
		err = s.Codec.Decode(kind, source.Data, prev)
	} else {
		err = s.Codec.Decode(kind, source.Data, &prev)
	}
	if err != nil {
		return fmt.Errorf("decoding prev of type %T: %w", val, err)
	}
	if diff := cmp.Diff(prev, curr, append(s.Options, opts...)...); diff != "" {
		return NewDiffError(diff, s.Color)
	}

	return nil
}
