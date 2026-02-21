package internal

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
	key := r.key(v)
	r.options[key] = append(r.options[key], opts...)
}

func (r *Registry) Set(v any, opts ...Options) {
	key := r.key(v)
	r.options[key] = opts
}

func (r *Registry) Get(v any) []Options {
	key := r.key(v)
	return r.options[key]
}

func (r *Registry) key(v any) reflect.Type {
	return reflect.Indirect(reflect.ValueOf(v)).Type()
}
