package snapshot

type Options func(r *Runner)

func WithUpdate(update bool) Options {
	return func(r *Runner) {
		r.update = update
	}
}

func WithFilters(filters map[string]string) Options {
	return func(r *Runner) {
		r.filters = filters
	}
}
