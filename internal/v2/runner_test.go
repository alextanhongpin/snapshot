package v2_test

import (
	"context"
	"errors"
	"testing"

	"github.com/alextanhongpin/evaltest"
	v2 "github.com/alextanhongpin/snapshot/internal/v2"
	"golang.org/x/tools/txtar"
)

func TestRunner(t *testing.T) {
	type Input struct {
		Name string
		Data any
	}
	evaltest.Run(t, func(t *testing.T, ctx context.Context, input []Input) (string, error) {
		log := v2.NewLog()
		runner := v2.NewRunner(nil)
		codec := v2.NewStructCodec(v2.BaseCodec{})
		for _, input := range input {
			err := runner.Run(input.Name, input.Data, codec)
			evaltest.Log(ctx, evaltest.NewT[Input, any]("run", input, nil, err))
		}
		return string(txtar.Format(log.Archive())), nil
	})
}

func TestRunnerHistory(t *testing.T) {
	type Item struct {
		Name string
		Data any
	}
	type Input struct {
		Curr []Item
		Prev []Item
	}
	evaltest.Run(t, func(t *testing.T, ctx context.Context, input Input) (string, error) {
		log := v2.NewLog()
		cfg := v2.DefaultConfig()
		cfg.Appender = log
		runner := v2.NewRunner(cfg)
		codec := v2.NewStructCodec(v2.BaseCodec{})
		for _, item := range input.Prev {
			err := runner.Run(item.Name, item.Data, codec)
			if err != nil {
				return "", err
			}
		}

		log.SetOffset(0)
		runner = v2.NewRunner(cfg)
		for _, item := range input.Curr {
			err := runner.Run(item.Name, item.Data, codec)
			if _, ok := errors.AsType[*v2.DiffError](err); ok {
				// Remove "diff" error that is messing up with the tests.
				err = &v2.DiffError{Message: "conflict"}
			}
			evaltest.Log(ctx, evaltest.NewT[Item, any]("run", item, nil, err))
		}
		return string(txtar.Format(log.Archive())), nil
	})
}
