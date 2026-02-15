package snapshot_test

import (
	"bytes"
	"flag"
	"math/rand"
	"os"
	"testing"

	"github.com/alextanhongpin/snapshot"
	"github.com/alextanhongpin/snapshot/internal"
)

var update bool

func TestMain(m *testing.M) {
	flag.BoolVar(&update, "update", false, "update the snapshot")
	flag.Parse()

	os.Exit(m.Run())
}

func TestSnapshot_types(t *testing.T) {
	values := []any{
		1,
		2.3,
		true,
		false,
		"hello world",
		[]int{1, 2, 3},
		map[string]any{"foo": "bar"},
	}

	s := snapshot.New(t)
	for _, v := range values {
		s.Snap(v)
	}
}

func TestSnapshot_update(t *testing.T) {
	values := []string{"hello", "world"}
	for _, v := range values {
		s := snapshot.New(t, snapshot.WithUpdate(update, true))
		s.Snap(v)
		err := s.Save()
		if err != nil {
			t.Fatal(err)
		}
		b, err := os.ReadFile(s.Path())
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Contains(b, []byte(v)) {
			t.Fatal("did not update")
		}
	}

	s := snapshot.New(t)
	err := os.Remove(s.Path())
	if err != nil {
		t.Fatal(err)
	}
}

func TestSnapshot_WithFilter(t *testing.T) {
	s := snapshot.New(t, snapshot.WithFilters(map[string]string{
		`(The password is)\s+(\w+)`: "$1 [REDACTED]",
	}))
	s.Snap("The password is 123456")
}

func TestSnapshot_WithMaskFields(t *testing.T) {
	type User struct {
		Password string  `json:"password"`
		Friends  []*User `json:"friends"`
	}
	s := snapshot.New(t, snapshot.WithFormatter(
		internal.NewJsonFormatter(internal.WithMaskFields("password")),
	))
	s.Snap(&User{
		Password: "12345678",
		Friends:  []*User{{Password: "87654321"}, {Password: "0000"}},
	})
}

func TestSnapshot_WithMaskPaths(t *testing.T) {
	type User struct {
		Password string  `json:"password"`
		Friends  []*User `json:"friends"`
	}
	s := snapshot.New(t, snapshot.WithFormatter(
		internal.NewJsonFormatter(internal.WithMaskPaths("friends[].password")),
	))
	s.Snap(&User{
		Password: "12345678",
		Friends:  []*User{{Password: "87654321"}, {Password: "0000"}},
	})
}

func TestSnapshot_WithRemoveFields(t *testing.T) {
	type User struct {
		ID      int     `json:"id"`
		Friends []*User `json:"friends"`
	}
	s := snapshot.New(t, snapshot.WithFormatter(
		internal.NewJsonFormatter(internal.WithRemoveFields("id")),
	))
	s.Snap(&User{
		ID:      rand.Intn(1000),
		Friends: []*User{{ID: rand.Intn(1000)}, {ID: rand.Intn(1000)}},
	})
}

func TestSnapshot_WithRemovePaths(t *testing.T) {
	type User struct {
		ID      int     `json:"id"`
		Friends []*User `json:"friends"`
	}
	s := snapshot.New(t, snapshot.WithFormatter(
		internal.NewJsonFormatter(internal.WithRemovePaths("friends[].id")),
	))
	s.Snap(&User{
		Friends: []*User{{ID: rand.Intn(1000)}, {ID: rand.Intn(1000)}},
	})
}
