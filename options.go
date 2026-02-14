package snapshot

import "github.com/alextanhongpin/snapshot/internal"

type Options func(r *Runner)

func WithUpdate(update bool) Options {
	return func(r *Runner) {
		r.update = update
	}
}

func WithFilters(m map[string]string) Options {
	return func(r *Runner) {
		r.filter = internal.NewMultiFilter(m)
	}
}

func WithMaskFields(fields ...string) Options {
	return func(r *Runner) {
		r.maskFields = fields
	}
}

func WithIgnoreFields(fields ...string) Options {
	return func(r *Runner) {
		r.ignoreFields = fields
	}
}
