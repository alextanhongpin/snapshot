package eval

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/goccy/go-yaml"

	"github.com/expr-lang/expr"
)

const (
	StatusPass = "PASS"
	StatusFail = "FAIL"
)

type Eval struct {
	Name   string `json:"name"`
	Expr   string `json:"expr"`
	Status string `json:"status"`
	Reason string `json:"reason,omitempty"`
}

type Test[T, V any] struct {
	Name   string            `json:"name"`
	Input  T                 `json:"input"`
	Output V                 `json:"output,omitempty"`
	Error  string            `json:"error,omitempty"`
	Evals  []*Eval           `json:"evals,omitempty"`
	Status string            `json:"status"`
	Reason string            `json:"reason,omitempty"`
	Tests  []*Test[any, any] `json:"tests,omitempty"`
}

func (t *Test[T, V]) AddSubTest(test *Test[any, any]) {
	st, ok := t.find(test.Name)
	if ok {
		st.Input = test.Input
		st.Output = test.Output
		st.Error = test.Error
		return
	}
	t.Tests = append(t.Tests, test)
}

func (t *Test[T, V]) find(name string) (*Test[any, any], bool) {
	for _, test := range t.Tests {
		if test.Name == name {
			return test, true
		}
	}

	return nil, false
}

// TODO: Add options WithEvals, WithOutput
func Run[T, V any](t *testing.T, exec Exec[T, V]) {
	path := filepath.Join("testdata", fmt.Sprintf("%s.yaml", t.Name()))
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

	var tests []*Test[T, V]
	err = yaml.Unmarshal(b, &tests)
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range tests {
		t.Run(test.Name, func(t *testing.T) {
			ctx := t.Context()
			test.Error = ""
			sess := &Session{name: test.Name}
			test.Output, err = exec(t, withSessionContext(ctx, sess), test.Input)
			if err != nil {
				test.Error = err.Error()
			}

			for _, rec := range sess.tests {
				test.AddSubTest(rec)
			}
			if err := test.Evaluate(); err != nil {
				t.Error(err)
			}
		})
	}

	b, err = yaml.Marshal(tests)
	if err != nil {
		t.Fatal(err)
	}
	err = os.WriteFile(path, b, 0o644)
	if err != nil {
		t.Fatal(err)
	}

	if len(tests) == 0 {
		t.Fatal("no evaluation tests")
	}
}

type Exec[T, V any] = func(*testing.T, context.Context, T) (V, error)

type contextKey string

const sessionKey contextKey = "session"

func withSessionContext(ctx context.Context, sess *Session) context.Context {
	if ctx.Value(sessionKey) != nil {
		panic("cannot nest session")
	}

	ctx = context.WithValue(ctx, sessionKey, sess)
	return ctx
}

func sessionValue(ctx context.Context) *Session {
	t, ok := ctx.Value(sessionKey).(*Session)
	if !ok {
		fmt.Printf("session not found: %T %v\n", ctx.Value(sessionKey), t)
		return &Session{}
	}
	return t
}

func TestContext(ctx context.Context) *Session {
	return sessionValue(ctx)
}

type Session struct {
	name  string
	tests []*Test[any, any]
}

func (t *Session) Name() string {
	return t.name
}

func (t *Session) Record(name string, input any, output any, err error) {
	var errMsg string
	if err != nil {
		errMsg = err.Error()
	}
	t.tests = append(t.tests, &Test[any, any]{
		Name:   name,
		Input:  input,
		Output: output,
		Error:  errMsg,
	})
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
				var got any
				switch {
				case strings.Contains(eval.Expr, "output"):
					got = t.Output
				case strings.Contains(eval.Expr, "error"):
					got = t.Error
				case strings.Contains(eval.Expr, "input"):
					got = t.Input
				default:
					return fmt.Errorf("evaluating: %s", eval.Expr)
				}
				eval.Status = StatusFail
				eval.Reason = fmt.Sprintf("want %s, got %#v", eval.Expr, got)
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
