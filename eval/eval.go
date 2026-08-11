package eval

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"sigs.k8s.io/yaml"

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

type Step[T, V any] struct {
	Name   string  `json:"name"`
	Input  T       `json:"input"`
	Output V       `json:"output,omitempty"`
	Error  string  `json:"error,omitempty"`
	Evals  []*Eval `json:"evals,omitempty"`
	Status string  `json:"status"`
	Reason string  `json:"reason,omitempty"`
}

type AggregateStep[T, V any] struct {
	*Step[T, V]
	Steps []*Step[any, any] `json:"steps,omitempty"`
}

func (s *AggregateStep[T, V]) Pass() error {
	if s.Step.Status != StatusPass {
		return fmt.Errorf("%s: %s", s.Step.Name, s.Step.Reason)
	}
	for _, step := range s.Steps {
		if step.Status != StatusPass {
			return fmt.Errorf("%s: %s", step.Name, step.Reason)
		}
	}
	return nil
}

func (s *AggregateStep[T, V]) Add(step *Step[any, any]) {
	st, ok := s.find(step.Name)
	if ok {
		st.Input = step.Input
		st.Output = step.Output
		st.Error = step.Error
		return
	}
	s.Steps = append(s.Steps, step)
}

func (s *AggregateStep[T, V]) find(name string) (*Step[any, any], bool) {
	for _, step := range s.Steps {
		if step.Name == name {
			return step, true
		}
	}

	return nil, false
}

func (s *AggregateStep[T, V]) Eval() error {
	err := s.Step.Eval()
	if err != nil {
		return err
	}
	for _, step := range s.Steps {
		err := step.Eval()
		if err != nil {
			return err
		}
	}
	return nil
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

	var steps []*AggregateStep[T, V]
	err = yaml.Unmarshal(b, &steps)
	if err != nil {
		t.Fatal(err)
	}
	for _, step := range steps {
		t.Run(step.Name, func(t *testing.T) {
			ctx := t.Context()
			step.Error = ""
			sess := &Session{name: step.Name}
			step.Output, err = exec(t, WithSessionContext(ctx, sess), step.Input)
			if err != nil {
				step.Error = err.Error()
			}

			for _, rec := range sess.steps {
				step.Add(rec)
			}
			if err := cmp.Or(step.Eval(), step.Pass()); err != nil {
				t.Error(err)
			}
		})
	}

	b, err = yaml.Marshal(steps)
	if err != nil {
		t.Fatal(err)
	}
	err = os.WriteFile(path, b, 0o644)
	if err != nil {
		t.Fatal(err)
	}

	if len(steps) == 0 {
		t.Fatal("no evaluation steps")
	}
}

type Exec[T, V any] = func(*testing.T, context.Context, T) (V, error)

type contextKey string

const sessionKey contextKey = "session"

func WithSessionContext(ctx context.Context, sess *Session) context.Context {
	if ctx.Value(sessionKey) != nil {
		panic("cannot nest session")
	}

	ctx = context.WithValue(ctx, sessionKey, sess)
	return ctx
}

func SessionFromContext(ctx context.Context) *Session {
	return SessionValue(ctx)
}

func SessionValue(ctx context.Context) *Session {
	s, ok := ctx.Value(sessionKey).(*Session)
	if !ok {
		fmt.Printf("session not found: %T %v\n", ctx.Value(sessionKey), s)
		return &Session{}
	}
	return s
}

type Session struct {
	name  string
	steps []*Step[any, any]
}

func (s *Session) Name() string {
	return s.name
}

func (s *Session) Record(name string, input any, output any, err error) {
	var errMsg string
	if err != nil {
		errMsg = err.Error()
	}
	s.steps = append(s.steps, &Step[any, any]{
		Name:   name,
		Input:  input,
		Output: output,
		Error:  errMsg,
	})
}

func (s *Step[T, V]) Eval() error {
	passes := len(s.Evals)
	for _, eval := range s.Evals {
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
		if s.Error != "" {
			runError = errors.New(s.Error)
		}
		output, err := expr.Run(program, map[string]any{
			"input":  s.Input,
			"output": s.Output,
			"error":  runError,
		})
		if err != nil {
			return err
		}
		switch v := output.(type) {
		case bool:
			if !v {
				passes--
				switch {
				case strings.Contains(eval.Expr, "output"):
					eval.Status = StatusFail
					eval.Reason = fmt.Sprintf("want %s, got %#v", eval.Expr, s.Output)
				case strings.Contains(eval.Expr, "error"):
					eval.Status = StatusFail
					eval.Reason = fmt.Sprintf("want %s, got %#v", eval.Expr, s.Error)
				case strings.Contains(eval.Expr, "input"):
					eval.Status = StatusFail
					eval.Reason = fmt.Sprintf("want %s, got %#v", eval.Expr, s.Input)
				default:
					return fmt.Errorf("evaluating: %s", eval)
				}
			}
		default:
			panic("output must be bool")
		}
	}
	if passes != len(s.Evals) {
		s.Status = StatusFail
		s.Reason = fmt.Sprintf("[%d/%d] evaluations passed", passes, len(s.Evals))
	} else {
		s.Status = StatusPass
		s.Reason = ""
	}
	return nil
}
