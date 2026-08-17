package evaltest

import (
	"context"
)

type contextKey string

const loggerKey contextKey = "logger"

func Log(ctx context.Context, data any) {
	loggerValue(ctx).Log(data)
}

func withLoggerContext(ctx context.Context, log *logger) context.Context {
	if ctx.Value(loggerKey) != nil {
		panic("cannot nest session")
	}

	ctx = context.WithValue(ctx, loggerKey, log)
	return ctx
}

func loggerValue(ctx context.Context) *logger {
	t, ok := ctx.Value(loggerKey).(*logger)
	if !ok {
		panic("logger context not found")
	}
	return t
}

type logger struct {
	logs []any
}

func (l *logger) Log(data any) {
	l.logs = append(l.logs, data)
}
