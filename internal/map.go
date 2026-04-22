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

type KV map[string]*Set[string]

func NewKV() KV {
	return make(KV)
}

func (kv KV) Add(key string, values ...string) {
	if _, ok := kv[key]; !ok {
		kv[key] = NewSet[string]()
	}
	for _, v := range values {
		kv[key].Add(v)
	}
}

func (kv KV) Remove(key string, values ...string) {
	if _, ok := kv[key]; !ok {
		return
	}
	for _, v := range values {
		kv[key].Remove(v)
	}
}

func (kv KV) Values(key string) []string {
	s, ok := kv[key]
	if ok {
		return s.Slice()
	}
	return nil
}
