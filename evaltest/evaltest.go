package evaltest

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/goccy/go-yaml"
	"github.com/sanity-io/litter"
)

type inputDto[T any] struct {
	Input  T       `json:"input"`
	Evals  []Eval  `json:"evals"`
	Groups []Group `json:"groups"`
}

func (i *inputDto[T]) hasEvals() bool {
	if len(i.Evals) > 0 {
		return true
	}
	for _, g := range i.Groups {
		fmt.Printf("%#v\n", g)
		if len(g.Evals) > 0 {
			return true
		}
	}
	return false
}

type outputDto struct {
	Output string `json:"output"`
	Err    string `json:"error,omitempty"`
	Logs   []any  `json:"logs,omitempty"`
}

func Run2[T, V any](t *testing.T, fn func(t *testing.T, ctx context.Context, input T) (V, error)) {
	t.Helper()
	root := filepath.Join("testdata", t.Name())
	err := os.MkdirAll(root, 0o755)
	if err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	configFile := filepath.Join("testdata", t.Name(), ".evaltest.yaml")
	t.Log("config file", configFile)
	var config Config
	if exists(configFile) {
		b, err := os.ReadFile(configFile)
		if err != nil {
			t.Fatal(err)
		}
		err = yaml.Unmarshal(b, &config)
		if err != nil {
			t.Fatal(err)
		}
		t.Log("loaded config", configFile)
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		dir := filepath.Join("testdata", t.Name(), entry.Name())
		inputFile := filepath.Join(dir, "input.yaml")
		outputFile := filepath.Join(dir, "output.yaml")
		errorFile := filepath.Join(dir, "error.yaml")
		err = os.Remove(errorFile)
		if err != nil && !os.IsNotExist(err) {
			// Handle other errors (e.g., permission denied)
			t.Fatal(err)
		}
		t.Run(entry.Name(), func(t *testing.T) {
			rawInput, err := os.ReadFile(inputFile)
			if err != nil {
				t.Fatal(err)
			}
			var input inputDto[T]
			if err := yaml.Unmarshal(rawInput, &input); err != nil {
				t.Fatal(err)
			}
			err = populateInputGroups(config, &input)
			if err != nil {
				t.Fatal(err)
			}
			ctx := t.Context()
			log := &logger{}
			output, runErr := fn(t, withLoggerContext(ctx, log), input.Input)
			var errMsg string
			if runErr != nil {
				errMsg = runErr.Error()
			}
			o := outputDto{
				Output: litter.Sdump(output),
				Err:    errMsg,
				Logs:   log.logs,
			}
			rawOutput, err := marshal(o)
			if err != nil {
				t.Fatal(err)
			}
			err = os.WriteFile(outputFile, rawOutput, 0o644)
			if err != nil {
				t.Fatal(err)
			}
			var failures []Eval
			for _, eval := range input.Evals {
				// TODO: Change error to error...
				if err := eval.Evaluate2(input.Input, output, runErr, o.Logs...); err != nil {
					t.Fatal(err)
				}
				if eval.Status == StatusFail {
					failures = append(failures, eval)
					t.Errorf("want %s, got %s", eval.Expr, eval.Reason)
				}
			}
			if len(failures) > 0 {
				b, err := marshal(failures)
				if err != nil {
					t.Fatal(err)
				}
				err = os.WriteFile(errorFile, b, 0o644)
				if err != nil {
					t.Fatal(err)
				}
			}

			if !input.hasEvals() {
				t.Fatal("no evals")
			}
		})
	}
}

func exists(path string) bool {
	info, err := os.Stat(path)
	if err == nil {
		return !info.IsDir()
	}
	if errors.Is(err, os.ErrNotExist) {
		return false
	}
	panic(err)
}

func marshal(v any) ([]byte, error) {
	return yaml.MarshalWithOptions(v,
		yaml.IndentSequence(true),
		yaml.UseLiteralStyleIfMultiline(true),
	)
}
