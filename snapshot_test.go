package snapshot_test

import (
	"bytes"
	"encoding/json"
	"flag"
	"io"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/alextanhongpin/snapshot"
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
		s := snapshot.New(t, snapshot.WithUpdate(update || true))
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

func TestSnapshot_yaml(t *testing.T) {
	type User struct {
		Name      string    `yaml:"name"`
		Age       int       `yaml:"age"`
		Married   bool      `yaml:"bool"`
		Password  string    `yaml:"password"`
		CreatedAt time.Time `yaml:"createdAt"`
	}
	s := snapshot.New(t,
		snapshot.WithFormatter(snapshot.NewYamlFormatter()),
		snapshot.WithMaskFields("password"),
		snapshot.WithIgnoreFields("createdAt"),
	)
	s.Snap(&User{
		Name:      "john",
		Age:       30,
		Married:   true,
		Password:  "1234",
		CreatedAt: time.Now(),
	})
}

func TestSnapshot_WithFilter(t *testing.T) {
	s := snapshot.New(t, snapshot.WithFilters(`(The password is)\s+(\w+)`, "$1 [REDACTED]"))
	s.Snap("The password is 123456")
}

func TestSnapshot_WithMaskFields(t *testing.T) {
	type User struct {
		Password string  `json:"password"`
		Friends  []*User `json:"friends"`
	}
	s := snapshot.New(t, snapshot.WithMaskFields("password"))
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
	s := snapshot.New(t, snapshot.WithMaskPaths("friends[].password"))
	s.Snap(&User{
		Password: "12345678",
		Friends:  []*User{{Password: "87654321"}, {Password: "0000"}},
	})
}

func TestSnapshot_WithIgnoreFields(t *testing.T) {
	type User struct {
		ID      int     `json:"id"`
		Friends []*User `json:"friends"`
	}
	s := snapshot.New(t, snapshot.WithIgnoreFields("id"))
	s.Snap(&User{
		ID:      10 + rand.Intn(90), // Ensure content length won't change (2 characters).
		Friends: []*User{{ID: 10 + rand.Intn(90)}, {ID: 10 + rand.Intn(90)}},
	})
}

func TestSnapshot_WithIgnorePaths(t *testing.T) {
	type User struct {
		ID      int     `json:"id"`
		Friends []*User `json:"friends"`
	}
	s := snapshot.New(t, snapshot.WithIgnorePaths("friends[].id"))
	s.Snap(&User{
		Friends: []*User{{ID: 10 + rand.Intn(90)}, {ID: 10 + rand.Intn(90)}},
	})
}

func TestHTTP(t *testing.T) {
	type Request struct {
		ID       int    `json:"id"`
		Password string `json:"password"`
	}

	type Response struct {
		Token     string    `json:"token"`
		Created   time.Time `json:"created"`
		ExpiresIn float64   `json:"expiresIn"`
	}

	b, err := json.Marshal(&Request{
		ID:       10 + rand.Intn(90),
		Password: "secret",
	})
	if err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest(http.MethodPost, "/tokens?z=last&a=first&limit=10&offset=20", bytes.NewReader(b))
	r.Header.Set("Authorization", "Bearer xyz")
	wr := httptest.NewRecorder()

	h := func(w http.ResponseWriter, r *http.Request) {
		b, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatal(err)
		}
		t.Log("Request:", string(b))
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(&Response{
			Created:   time.Now(),
			Token:     "some-token",
			ExpiresIn: (10 * time.Second).Seconds(),
		})
	}

	opts := []snapshot.Options{
		snapshot.WithIgnoreFields("id", "created"),
		snapshot.WithMaskFields("password", "token"),
		snapshot.WithMaskPaths("request.header.Authorization[]"),
		snapshot.WithOutput(t.Output()),
		snapshot.WithArtifact(true),
	}
	hf := snapshot.New(t, opts...).HTTP(http.HandlerFunc(h))
	hf.ServeHTTP(wr, r)

	w := wr.Result()
	b, err = io.ReadAll(w.Body)
	if err != nil {
		t.Fatal(err)
	}
	t.Log("Response:", string(b))
	t.Log(w.Status)
}

func TestSnapshot_WithRegistry(t *testing.T) {
	type Foo struct {
		Foo string
		Bar string
	}
	type Bar struct {
		Foo string
		Bar string
	}

	reg := snapshot.NewRegistry()
	reg.Add(Foo{}, snapshot.WithMaskFields("foo"))
	reg.Add(Bar{}, snapshot.WithMaskFields("bar"))
	foo := Foo{"Foo", "Foo"}
	bar := Bar{"Bar", "Bar"}
	foop := &Foo{"Foo", "Foo"}

	snap := snapshot.New(t,
		snapshot.WithRegistry(reg),
		snapshot.WithOutput(t.Output()),
	)
	snap.Snap(foo)
	snap.Snap(bar)
	snap.Snap(foop)
}
