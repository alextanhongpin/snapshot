package snapshot

import "reflect"

type Registry struct {
	options map[reflect.Type][]Options
}

func NewRegistry() *Registry {
	return &Registry{
		options: make(map[reflect.Type][]Options),
	}
}

func (r *Registry) Add(v any, opts ...Options) {
	key := reflect.TypeOf(v)
	r.options[key] = append(r.options[key], opts...)
}

func (r *Registry) Set(v any, opts ...Options) {
	r.options[reflect.TypeOf(v)] = opts
}

func (r *Registry) Get(v any) []Options {
	return r.options[reflect.TypeOf(v)]
}
