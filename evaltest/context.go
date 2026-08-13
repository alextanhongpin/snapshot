package evaltest

import (
	"context"
	"fmt"
)

type contextKey string

const recorderKey contextKey = "recorder"

func FromContext(ctx context.Context) recorder {
	return recorderValue(ctx)
}

func withRecorderContext(ctx context.Context, rec recorder) context.Context {
	if ctx.Value(recorderKey) != nil {
		panic("cannot nest session")
	}

	ctx = context.WithValue(ctx, recorderKey, rec)
	return ctx
}

type recorder interface {
	Record(name string, input any, output any, err error)
	Name() string
}

func recorderValue(ctx context.Context) recorder {
	t, ok := ctx.Value(recorderKey).(recorder)
	if !ok {
		panic(fmt.Errorf("recorder not found: %T %v\n", ctx.Value(recorderKey), t))
	}
	return t
}
