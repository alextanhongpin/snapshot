package snapshot

import "github.com/alextanhongpin/snapshot/internal"

type Options func(r *Runner)

func WithUpdate(updates ...bool) Options {
	return func(r *Runner) {
		for _, u := range updates {
			if u {
				r.update = u
				break
			}
		}
	}
}

func WithFilters(m map[string]string) Options {
	return func(r *Runner) {
		r.filter = internal.NewFilter(m)
	}
}

func WithFormatter(f formatter) Options {
	return func(r *Runner) {
		r.formatter = f
	}
}

func WithComparer(c comparer) Options {
	return func(r *Runner) {
		r.comparer = c
	}
}

func WithName() {}
func WithDir()  {}
