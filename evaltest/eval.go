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
	"github.com/sanity-io/litter"
)

const (
	StatusPass = "PASS"
	StatusFail = "FAIL"
)

type executor[T, V any] = func(*testing.T, context.Context, T) (V, error)

func newErrorMessage(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

type readOnlyTest[T any] struct {
	Name        string               `json:"name"`
	Description string               `json:"description"`
	Metadata    map[string]any       `json:"metadata"`
	Input       T                    `json:"input"`
	Evals       []*readOnlyEval      `json:"evals"`
	Tests       []*readOnlyTest[any] `json:"tests"`
}

func newTest[T any](old *readOnlyTest[T], input T, output any, err error, tests ...*Test[any]) *Test[T] {
	return &Test[T]{
		Name:        old.Name,
		Description: old.Description,
		Metadata:    old.Metadata,
		Input:       input,
		Output:      litter.Sdump(output),
		output:      output,
		Error:       newErrorMessage(err),
		Evals:       newEvals(old.Evals),
		Status:      "",
		Reason:      "",
		Tests:       tests,
	}
}

type readOnlyEval struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Expr        string `json:"expr"`
}

func newEvals(evals []*readOnlyEval) []*Eval {
	res := make([]*Eval, len(evals))
	for i, e := range evals {
		res[i] = &Eval{
			Name:        e.Name,
			Description: e.Description,
			Expr:        e.Expr,
		}
	}
	return res
}

type Eval struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Expr        string `json:"expr"`
	Status      string `json:"status,omitempty"`
	Reason      string `json:"reason,omitempty"`
}

type Test[T any] struct {
	Name        string         `json:"name"`
	Description string         `json:"description,omitempty"`
	Metadata    map[string]any `json:"metadata,omitempty"`
	Input       T              `json:"input"`
	Output      string         `json:"output,omitempty"`
	output      any
	Error       string       `json:"error,omitempty"`
	Evals       []*Eval      `json:"evals,omitempty"`
	Status      string       `json:"status,omitempty"`
	Reason      string       `json:"reason,omitempty"`
	Tests       []*Test[any] `json:"tests,omitempty"`
}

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
	w, err := newDelayedWriter(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = w.Close()
	}()
	runner := NewRunner(r, w, NewYAMLCodec(), exec)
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

func Load[T any](codec codec, reader io.Reader) ([]T, error) {
	var res []T
	dec := codec.NewDecoder(reader)
	for {
		var t T
		err := dec.Decode(&t)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
		res = append(res, t)
	}

	return res, nil
}

func (r *Runner[T, V]) Run(t *testing.T) {
	t.Helper()

	codec := r.c
	writer := r.w
	reader := r.r
	exec := r.e

	roTests, err := Load[readOnlyTest[T]](codec, reader)
	if err != nil {
		t.Fatal(err)
	}

	var tests []*Test[T]
	enc := codec.NewEncoder(writer)
	for _, ro := range roTests {
		t.Run(ro.Name, func(t *testing.T) {
			ctx := t.Context()
			rec := &testRecorder[T, V]{test: &ro}
			output, err := exec(t, withRecorderContext(ctx, rec), ro.Input)
			test := newTest(&ro, ro.Input, output, err, rec.tests...)
			tests = append(tests, test)

			err = test.Evaluate()
			if err != nil {
				t.Error(err)
			}

			err = enc.Encode(test)
			if err != nil {
				t.Fatal(err)
			}
		})
	}
	if len(tests) == 0 {
		t.Fatal("no tests")
	}
}

func (t *Test[T]) Evaluate() error {
	if len(t.Evals) == 0 {
		return errors.New("no evals")
	}
	passes := len(t.Evals)
	for _, eval := range t.Evals {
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
			"output": t.output,
			"err":    runError,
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
				case strings.Contains(eval.Expr, "err"):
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
			} else {
				eval.Status = StatusPass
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
			return fmt.Errorf("evaluating subtests: %w", err)
		}
	}
	if t.Status != StatusPass {
		return fmt.Errorf("%s: %s", t.Name, t.Reason)
	}
	return nil
}

type testRecorder[T, V any] struct {
	test  *readOnlyTest[T]
	tests []*Test[any]
}

func (t *testRecorder[T, V]) find(name string) (*readOnlyTest[any], bool) {
	for _, test := range t.test.Tests {
		if test.Name == name {
			return test, true
		}
	}
	return nil, false
}

func (t *testRecorder[T, V]) Record(name string, input any, output any, err error) {
	old, ok := t.find(name)
	if ok {
		test := newTest(old, input, output, err)
		t.tests = append(t.tests, test)
		return
	}
	t.tests = append(t.tests, &Test[any]{
		Name:   name,
		Input:  input,
		Output: litter.Sdump(output),
		output: output,
		Error:  newErrorMessage(err),
	})
}

func (t *testRecorder[T, V]) Name() string {
	return t.test.Name
}

type delayedWriter struct {
	file        *os.File
	isTruncated bool
}

func newDelayedWriter(path string) (*delayedWriter, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return nil, err
	}

	return &delayedWriter{
		file: f,
	}, nil
}

func (dw *delayedWriter) Close() error {
	return dw.file.Close()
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
