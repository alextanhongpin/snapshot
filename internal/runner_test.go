package internal_test

import (
	"errors"
	"testing"

	"github.com/alextanhongpin/evaltest"
	"github.com/alextanhongpin/snapshot/internal"
	"golang.org/x/tools/txtar"
)

func TestRunner(t *testing.T) {
	type Input struct {
		Name string
		Data any
	}
	evaltest.Run(t, func(t *evaltest.T, input []Input) (string, error) {
		log := internal.NewTxtarStore()
		archive := log.Archive()
		archive.Comment = nil
		runner := internal.NewRunner(nil)
		codec := internal.NewStructCodec()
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
		log := internal.NewTxtarStore()
		archive := log.Archive()
		archive.Comment = nil
		cfg := internal.DefaultConfig()
		cfg.Store = log
		runner := internal.NewRunner(cfg)
		codec := internal.NewStructCodec()
		for _, item := range input.Prev {
			err := runner.Run(item.Name, item.Data, codec)
			if err != nil {
				return "", err
			}
		}

		log.SetOffset(0)
		runner = internal.NewRunner(cfg)
		for _, item := range input.Curr {
			err := runner.Run(item.Name, item.Data, codec)
			if _, ok := errors.AsType[*internal.DiffError](err); ok {
				// Remove "diff" error that is messing up with the tests.
				err = &internal.DiffError{Message: "conflict"}
			}
			t.Log[Item, any]("run", item, nil, err)
		}
		return string(txtar.Format(log.Archive())), nil
	})
}
