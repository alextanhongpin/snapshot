package evaltest

import (
	"fmt"
	"slices"
)

type Config struct {
	Groups []*readOnlyGroup `json:"groups"`
}

func (c Config) findGroup(name string) (*readOnlyGroup, bool) {
	for _, g := range c.Groups {
		if g.Name == name {
			return g, true
		}
	}
	return nil, false
}

func populateInputGroups[T any](cfg Config, test *inputDto[T]) error {
	for i, g := range test.Groups {
		grp, ok := cfg.findGroup(g.Name)
		if !ok {
			return fmt.Errorf("group not found: %s", g.Name)
		}
		fmt.Println("cloning...", grp.Evals)
		g.Evals = slices.Clone(newEvals(grp.Evals))
		if len(g.Evals) == 0 {
			return fmt.Errorf("no evals for group: %s", g.Name)
		}
		test.Groups[i] = g
	}

	return nil
}

func populateGroups[T any](cfg *Config, test *Test[T]) error {
	for _, g := range test.Groups {
		grp, ok := cfg.findGroup(g.Name)
		if !ok {
			return fmt.Errorf("group not found: %s", g.Name)
		}
		g.Evals = slices.Clone(newEvals(grp.Evals))
		if len(g.Evals) == 0 {
			return fmt.Errorf("no evals for group: %s", g.Name)
		}
	}
	for _, t := range test.Tests {
		err := populateGroups[any](cfg, t)
		if err != nil {
			return err
		}
	}

	return nil
}

type readOnlyGroup struct {
	Name  string          `json:"name"`
	Evals []*readOnlyEval `json:"evals"`
}

type Group struct {
	Name   string  `json:"name"`
	Evals  []*Eval `json:"evals"`
	Status string  `json:"status"`
	Reason string  `json:"reason,omitempty"`
}

func newGroups(groups []*readOnlyGroup) []*Group {
	res := make([]*Group, len(groups))
	for i, g := range groups {
		res[i] = &Group{
			Name:  g.Name,
			Evals: newEvals(g.Evals),
		}
	}
	return res
}
