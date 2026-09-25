package internal_test

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/alextanhongpin/snapshot/internal"
	"github.com/google/go-cmp/cmp/cmpopts"
)

func TestSnapshot_InMemoryStore(t *testing.T) {
	store := internal.NewInMemoryStore()
	snapshot := internal.NewSnapshot(store)

	err := snapshot.Snap("foo", "text", "foo")
	if err != nil {
		t.Fatal(err)
	}

	store.Source = store.Destination
	store.Destination = nil
	store.Offset = 0

	err = snapshot.Snap("bar", "text", "bar")
	if _, ok := errors.AsType[*internal.DiffError](err); !ok {
		t.Fatalf("want *DiffError, got %T", err)
	}
}

func TestSnapshot_TxtarStore(t *testing.T) {
	store, err := internal.NewTxtarStore(fmt.Sprintf("testdata/%s.snap", t.Name()))
	if err != nil {
		t.Fatal(err)
	}
	type User struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
	}

	snapshot := internal.NewSnapshot(store, cmpopts.IgnoreFields(User{}, "ID"))
	err = snapshot.Snap("foo", "json", User{
		ID:   rand.N(100),
		Name: t.Name(),
	})
	if err != nil {
		t.Fatal(err)
	}
	err = store.Save()
	if err != nil {
		t.Fatal(err)
	}
}
