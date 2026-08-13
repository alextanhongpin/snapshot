package evaltest

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/expr-lang/expr"
)

const (
	StatusPass = "PASS"
	StatusFail = "FAIL"
)

type executor[T, V any] = func(*testing.T, context.Context, T) (V, error)

type Eval struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Expr        string `json:"expr"`
	Status      string `json:"status"`
	Reason      string `json:"reason,omitempty"`
}

type Test[T, V any] struct {
	Name        string            `json:"name"`
	Description string            `json:"description,omitempty"`
	Metadata    map[string]any    `json:"metadata,omitempty"`
	Input       T                 `json:"input"`
	Output      V                 `json:"output,omitempty"`
	Error       string            `json:"error,omitempty"`
	Evals       []*Eval           `json:"evals,omitempty"`
	Status      string            `json:"status"`
	Reason      string            `json:"reason,omitempty"`
	Tests       []*Test[any, any] `json:"tests,omitempty"`
	tests       []*Test[any, any]
}

func (t *Test[T, V]) Record(name string, input any, output any, err error) {
	var errMsg string
	if err != nil {
		errMsg = err.Error()
	}
	t.AddSubTest(&Test[any, any]{
		Name:   name,
		Input:  input,
		Output: output,
		Error:  errMsg,
	})
}

func (t *Test[T, V]) AddSubTest(test *Test[any, any]) {
	if st, ok := t.find(test.Name); ok {
		st.Input = test.Input
		st.Output = test.Output
		st.Error = test.Error
		t.Tests = append(t.Tests, st)
	} else {
		t.Tests = append(t.Tests, test)
	}
}

func (t *Test[T, V]) find(name string) (*Test[any, any], bool) {
	for _, test := range t.tests {
		if test.Name == name {
			return test, true
		}
	}

	return nil, false
}

// TODO: Add options WithEvals, WithOutput
func Run[T, V any](t *testing.T, exec executor[T, V]) {
	t.Helper()
	path := filepath.Join("testdata", t.Name()+".yaml")
	err := os.MkdirAll(filepath.Dir(path), 0o755)
	if err != nil {
		t.Fatal(err)
	}

	b, err := os.ReadFile(path)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			t.Fatal(err)
		}
	}
	r := bytes.NewReader(b)
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	runner := NewRunner(r, &delayedWriter{file: f}, NewYAMLCodec(), exec)
	runner.Run(t)
}

type Runner[T, V any] struct {
	e executor[T, V]
	c codec
	r io.Reader
	w io.Writer
}

func NewRunner[T, V any](r io.Reader, w io.Writer, c codec, e executor[T, V]) *Runner[T, V] {
	return &Runner[T, V]{
		e: e,
		c: c,
		r: r,
		w: w,
	}
}

func Load[T, V any](codec codec, reader io.Reader, transform func(*Test[T, V]) error) ([]*Test[T, V], error) {
	var tests []*Test[T, V]
	dec := codec.NewDecoder(reader)
	for {
		var test Test[T, V]
		err := dec.Decode(&test)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
		if transform != nil {
			err := transform(&test)
			if err != nil {
				return nil, err
			}
		}
		tests = append(tests, &test)
	}

	return tests, nil
}

func (r *Runner[T, V]) Run(t *testing.T) {
	t.Helper()

	codec := r.c
	writer := r.w
	reader := r.r
	exec := r.e

	tests, err := Load(codec, reader, func(test *Test[T, V]) error {
		test.tests = test.Tests
		test.Tests = nil
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	enc := codec.NewEncoder(writer)
	for _, test := range tests {
		t.Run(test.Name, func(t *testing.T) {
			ctx := t.Context()
			test.Error = ""
			res, err := exec(t, withRecorderContext(ctx, &testRecorder[T, V]{test}), test.Input)
			if err != nil {
				test.Error = err.Error()
			} else {
				test.Output = res
			}
			if err := test.Evaluate(); err != nil {
				t.Error(err)
			}
		})
		err := enc.Encode(test)
		if err != nil {
			t.Fatal(err)
		}
	}

	if len(tests) == 0 {
		t.Fatal("no evaluation tests")
	}
}

func (t *Test[T, V]) Evaluate() error {
	passes := len(t.Evals)
	for _, eval := range t.Evals {
		eval.Status = StatusPass
		eval.Reason = ""
		if eval.Name == "ok" {
			eval.Expr = "error == nil"
		}
		if eval.Name == "err" {
			eval.Expr = "error != nil"
		}
		if eval.Expr == "" {
			panic("empty expr")
		}
		program, err := expr.Compile(eval.Expr)
		if err != nil {
			return err
		}
		var runError error
		if t.Error != "" {
			runError = errors.New(t.Error)
		}
		output, err := expr.Run(program, map[string]any{
			"input":  t.Input,
			"output": t.Output,
			"error":  runError,
		})
		if err != nil {
			return err
		}
		switch v := output.(type) {
		case bool:
			if !v {
				passes--
				var got string
				switch {
				case strings.Contains(eval.Expr, "output"):
					b, err := json.Marshal(t.Output)
					if err != nil {
						return err
					}
					got = string(b)
				case strings.Contains(eval.Expr, "error"):
					got = t.Error
				case strings.Contains(eval.Expr, "input"):
					b, err := json.Marshal(t.Input)
					if err != nil {
						return err
					}
					got = string(b)
				default:
					return fmt.Errorf("evaluating: %s", eval.Expr)
				}
				eval.Status = StatusFail
				eval.Reason = got
			}
		default:
			panic("output must be bool")
		}
	}
	if passes != len(t.Evals) {
		t.Status = StatusFail
		t.Reason = fmt.Sprintf("[%d/%d] evaluations passed", passes, len(t.Evals))
	} else {
		t.Status = StatusPass
		t.Reason = ""
	}
	for _, test := range t.Tests {
		if err := test.Evaluate(); err != nil {
			return err
		}
	}
	if t.Status != StatusPass {
		return fmt.Errorf("%s: %s", t.Name, t.Reason)
	}
	return nil
}

type testRecorder[T, V any] struct {
	test *Test[T, V]
}

func (t *testRecorder[T, V]) Record(name string, input any, output any, err error) {
	t.test.Record(name, input, output, err)
}

func (t *testRecorder[T, V]) Name() string {
	return t.test.Name
}

type delayedWriter struct {
	file        *os.File
	isTruncated bool
}

// Write truncates the file on the first write attempt rather than at open time.
func (dw *delayedWriter) Write(p []byte) (n int, err error) {
	if !dw.isTruncated {
		// Truncate file size to 0
		if err := dw.file.Truncate(0); err != nil {
			return 0, err
		}
		// Reset the I/O read/write offset back to the beginning
		if _, err := dw.file.Seek(0, 0); err != nil {
			return 0, err
		}
		dw.isTruncated = true
	}
	return dw.file.Write(p)
}
