package evaltest

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"testing"

	"github.com/alextanhongpin/snapshot/evaltest/pkg/dump"
	"github.com/expr-lang/expr"
	"github.com/sergi/go-diff/diffmatchpatch"
)

var (
	dmp          = diffmatchpatch.New()
	defaultCodec = NewYAMLCodec()
	update       = sync.OnceValue(func() bool {
		ok, _ := strconv.ParseBool(os.Getenv("EVALTEST_UPDATE"))
		return ok
	})
)

const (
	configFile = ".evaltest.yaml"
	rootDir    = "testdata"
)

type executor[T, V any] = func(*testing.T, context.Context, T) (V, error)

type Eval struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Expr        string `json:"expr"`
}

type Config[T any] struct {
	Name  string `json:"name"`
	Input T      `json:"input"`
	Evals []Eval `json:"evals"`
}

func (c *Config[T]) hasEvals() bool {
	return len(c.Evals) > 0
}

type T[K, V any] struct {
	Input  K     `expr:"input"` // Can use both "input" or "Input"
	Output V     `expr:"output"`
	Error  error `expr:"err"`
	Logs   []any `expr:"logs"`
}

func Run[K, V any](t *testing.T, fn func(t *testing.T, ctx context.Context, input K) (V, error)) {
	t.Helper()
	testDir := filepath.Join(rootDir, t.Name())
	err := os.MkdirAll(testDir, 0o755)
	if err != nil {
		t.Fatal(err)
	}

	inputFile := filepath.Join(testDir, configFile)
	f, err := os.Open(inputFile)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = f.Close()
	}()
	dec := defaultCodec.NewDecoder(f)

	var inputs int
	for {
		var cfg Config[K]
		err := dec.Decode(&cfg)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		t.Run(cfg.Name, func(t *testing.T) {
			ctx := t.Context()
			log := &logger{name: cfg.Name}
			output, err := fn(t, withLoggerContext(ctx, log), cfg.Input)
			o := T[K, V]{
				Input:  cfg.Input,
				Output: output,
				Error:  err,
				Logs:   log.logs,
			}
			outputFile := filepath.Join(rootDir, t.Name()+".dump")
			err = snapshot(outputFile, o)
			if err != nil {
				t.Fatal(err)
			}
			for _, eval := range cfg.Evals {
				if eval.Expr == "" {
					t.Fatal("empty expr")
				}
				prog, err := expr.Compile(eval.Expr)
				if err != nil {
					t.Fatal(err)
				}
				val, err := expr.Run(prog, o)
				if err != nil {
					t.Fatal(err)
				}
				pass, ok := val.(bool)
				if !ok {
					t.Fatal("eval must return bool")
				} else if !pass {
					t.Errorf("evaluating: %s", eval.Expr)
				}
			}
			if !cfg.hasEvals() {
				t.Fatal("no evals")
			}
		})
		inputs++
	}
	if inputs == 0 {
		t.Fatal("no inputs")
	}
}

func snapshot(file string, v any) error {
	got := dump.SDump(v)
	b, err := os.ReadFile(file)
	if errors.Is(err, os.ErrNotExist) || update() {
		return os.WriteFile(file, []byte(got), 0o644)
	}
	if err != nil {
		return err
	}

	want := string(b)
	if want != got {
		diffs := dmp.DiffMain(want, got, false)
		// Outputs pretty, ANSI-colored string directly to terminal.
		return errors.New(dmp.DiffPrettyText(diffs))
	}
	return nil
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
