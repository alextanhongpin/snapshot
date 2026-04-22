package internal

import (
	"cmp"
	"maps"
	"slices"
)

type Set[T cmp.Ordered] struct {
	items map[T]struct{}
}

func NewSet[T cmp.Ordered]() *Set[T] {
	return &Set[T]{
		items: make(map[T]struct{}),
	}
}

func (s Set[T]) Add(item T) {
	s.items[item] = struct{}{}
}

func (s Set[T]) Remove(item T) {
	delete(s.items, item)
}

func (s Set[T]) Has(item T) bool {
	_, ok := s.items[item]
	return ok
}

func (s Set[T]) Slice() []T {
	return slices.Sorted(maps.Keys(s.items))
}
