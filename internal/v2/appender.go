package v2

type Log[T any] struct {
	data   []T
	loaded int
	offset int
}

var _ Appender[any] = (*Log[any])(nil)

func NewLog[T any](data ...T) *Log[T] {
	return &Log[T]{
		data:   data,
		loaded: len(data),
	}
}

// Append appends a new entry to end.
// Can only be appended once the offset reaches the end.
func (a *Log[T]) Append(v T) bool {
	if a.offset < a.loaded {
		return false
	}
	a.data = append(a.data, v)
	a.offset++
	return true
}

// Next moves the offset ahead.
func (a *Log[T]) Next() (T, bool) {
	if a.offset >= a.loaded {
		var zero T
		return zero, false
	}
	s := a.data[a.offset]
	a.offset++
	return s, true
}

func (a *Log[T]) All() []T {
	return a.data
}

func (a *Log[T]) Dirty() bool {
	return a.offset > a.loaded
}

func (a *Log[T]) Valid() bool {
	return a.offset >= a.loaded
}
