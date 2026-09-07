package v2_test

import (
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
	evaltest.Run(t, func(t *evaltest.T, input []Input) (string, error) {
		log := v2.NewLog()
		archive := log.Archive()
		archive.Comment = nil
		runner := v2.NewRunner(nil)
		codec := v2.NewStructCodec()
		for _, input := range input {
			err := runner.Run(input.Name, input.Data, codec)
			t.Log[Input, any]("run", input, nil, err)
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
	evaltest.Run(t, func(t *evaltest.T, input Input) (string, error) {
		log := v2.NewLog()
		archive := log.Archive()
		archive.Comment = nil
		cfg := v2.DefaultConfig()
		cfg.Appender = log
		runner := v2.NewRunner(cfg)
		codec := v2.NewStructCodec()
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
			t.Log[Item, any]("run", item, nil, err)
		}
		return string(txtar.Format(log.Archive())), nil
	})
}
