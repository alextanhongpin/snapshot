package snapshot_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"io"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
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

func TestSnapshot_yaml(t *testing.T) {
	type User struct {
		Name      string    `yaml:"name"`
		Age       int       `yaml:"age"`
		Married   bool      `yaml:"bool"`
		Password  string    `yaml:"password"`
		CreatedAt time.Time `yaml:"createdAt"`
	}
	s := snapshot.New(t,
		snapshot.WithKind("yaml"),
		snapshot.WithMask("password"),
		snapshot.WithIgnore("createdAt"),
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
	s := snapshot.New(t, snapshot.WithMask("password"))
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
	s := snapshot.New(t, snapshot.WithMask("$.friends[].password"))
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
	s := snapshot.New(t, snapshot.WithIgnore("id"))
	s.Snap(&User{
		ID:      rand.Intn(1000),
		Friends: []*User{{ID: rand.Intn(1000)}, {ID: rand.Intn(1000)}},
	})
}

func TestSnapshot_WithIgnorePaths(t *testing.T) {
	type User struct {
		ID      int     `json:"id"`
		Friends []*User `json:"friends"`
	}
	s := snapshot.New(t, snapshot.WithIgnore("$.friends[].id"))
	s.Snap(&User{
		Friends: []*User{{ID: rand.Intn(1000)}, {ID: rand.Intn(1000)}},
	})
}

func TestSnapshot_HTTPDynamicContentLength(t *testing.T) {
	body := strings.Repeat("foo", rand.Intn(10))
	b, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest(http.MethodGet, "/", bytes.NewReader(b))
	wr := httptest.NewRecorder()

	h := func(w http.ResponseWriter, r *http.Request) {
		var body string
		err := json.NewDecoder(r.Body).Decode(&body)
		if err != nil {
			t.Fatal(err)
		}
		defer r.Body.Close()
		_ = json.NewEncoder(w).Encode(body)
	}

	opts := []snapshot.Options{
		snapshot.WithOutput(t.Output()),
		snapshot.WithIgnore("$.request.body", "$.response.body"),
	}
	snap := snapshot.New(t, opts...)
	hf := snap.HTTP(http.HandlerFunc(h))
	hf.ServeHTTP(wr, r)

	w := wr.Result()
	b, err = io.ReadAll(w.Body)
	if err != nil {
		t.Fatal(err)
	}
	t.Log("Response:", string(b))
	t.Log(w.Status)

	snap.Snap(w.Status)
}

func TestSnapshot_HTTP(t *testing.T) {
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
		ID:       rand.Intn(1000),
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
		snapshot.WithIgnore("id", "created"),
		snapshot.WithMask("password", "token", "$.request.header.Authorization[]"),
		snapshot.WithOutput(t.Output()),
		snapshot.WithArtifactDir(t.ArtifactDir()),
	}
	snap := snapshot.New(t, opts...)
	hf := snap.HTTP(http.HandlerFunc(h))
	hf.ServeHTTP(wr, r)

	w := wr.Result()
	b, err = io.ReadAll(w.Body)
	if err != nil {
		t.Fatal(err)
	}
	t.Log("Response:", string(b))
	t.Log(w.Status)

	snap.Snap(w.Status)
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
	reg.Add(Foo{}, snapshot.WithMask("foo"))
	reg.Add(Bar{}, snapshot.WithMask("bar"))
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

type custom struct{}

func (c *custom) kind() string {
	return "custom"
}

func (c *custom) Parse(b []byte, kind string) (any, error) {
	if kind != c.kind() {
		return nil, errors.ErrUnsupported
	}
	return string(bytes.TrimSpace(b)), nil
}

func (c *custom) Format(v any, kind string) ([]byte, error) {
	if kind != c.kind() {
		return nil, errors.ErrUnsupported
	}
	return []byte("custom"), nil
}

func TestSnapshot_WithCustom(t *testing.T) {
	snap := snapshot.New(t,
		snapshot.WithFormatter(&custom{}),
		snapshot.WithKind("custom"),
		snapshot.WithParser(&custom{}),
	)
	snap.Snap("foo")
	snap.Snap(1)
	snap.Snap(false)
}
