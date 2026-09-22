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
	"strings"
	"testing"
	"time"

	"github.com/alextanhongpin/snapshot"
	"github.com/google/go-cmp/cmp/cmpopts"
)

var update bool

func TestMain(m *testing.M) {
	flag.BoolVar(&update, "snapshot.update", false, "update the snapshot")
	flag.Parse()

	os.Exit(m.Run())
}

func TestSnapshot_types(t *testing.T) {
	s := snapshot.New(t)
	s.JSON(1)
	s.JSON(2.3)
	s.JSON(true)
	s.JSON(false)
	s.JSON("hello world")
	s.JSON([]int{1, 2, 3})
	s.JSON(map[string]any{"foo": "bar"})
}

func TestSnapshot_text(t *testing.T) {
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
		s.Text(v)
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
		snapshot.Mask("password"),
		snapshot.Ignore("createdAt"),
	)
	s.YAML(&User{
		Name:      "john",
		Age:       30,
		Married:   true,
		Password:  "1234",
		CreatedAt: time.Now(),
	})
}

func TestSnapshot_WithFilter(t *testing.T) {
	s := snapshot.New(t, snapshot.Filter(`(The password is)\s+(\w+)`, "$1 [REDACTED]"))
	s.JSON("The password is 123456")
}

func TestSnapshot_WithMaskFields(t *testing.T) {
	type Friend struct {
		Password string `json:"password"`
	}
	type User struct {
		Password string    `json:"password"`
		Friends  []*Friend `json:"friends"`
	}
	s := snapshot.New(t, snapshot.Mask("password"))
	s.JSON(&User{
		Password: "12345678",
		Friends:  []*Friend{{Password: "87654321"}, {Password: "0000"}},
	})
}

func TestSnapshot_WithMaskPaths(t *testing.T) {
	type Friend struct {
		Password string `json:"password"`
	}
	type User struct {
		Password string    `json:"password"`
		Friends  []*Friend `json:"friends"`
	}
	s := snapshot.New(t, snapshot.Mask("$.friends[].password"))
	s.JSON(&User{
		Password: "12345678",
		Friends:  []*Friend{{Password: "87654321"}, {Password: "0000"}},
	})
}

func TestSnapshot_WithIgnoreFields(t *testing.T) {
	type Friend struct {
		ID int `json:"id"`
	}
	type User struct {
		ID      int       `json:"id"`
		Friends []*Friend `json:"friends"`
	}
	s := snapshot.New(t, snapshot.Ignore("id"), snapshot.CmpOpts(
		cmpopts.IgnoreFields(User{}, "ID"),
		cmpopts.IgnoreFields(Friend{}, "ID"),
	))
	s.JSON(&User{
		ID:      rand.Intn(1000),
		Friends: []*Friend{{ID: rand.Intn(1000)}, {ID: rand.Intn(1000)}},
	})
}

func TestSnapshot_WithIgnorePaths(t *testing.T) {
	type Friend struct {
		ID int `json:"id"`
	}
	type User struct {
		ID      int       `json:"id"`
		Friends []*Friend `json:"friends"`
	}
	s := snapshot.New(t, snapshot.CmpOpts(
		cmpopts.IgnoreFields(Friend{}, "ID"),
	))
	s.JSON(&User{
		Friends: []*Friend{{ID: rand.Intn(1000)}, {ID: rand.Intn(1000)}},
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

	opts := []snapshot.Option{
		snapshot.Ignore("$.request.body", "$.response.body"),
		snapshot.Update(update),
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

	snap.JSON(w.Status)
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

	opts := []snapshot.Option{
		snapshot.Ignore("id", "created"),
		snapshot.Mask("password", "token", "$.request.header.Authorization"),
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

	snap.JSON(w.Status)
}

type custom struct{}

func (c *custom) Kind() string {
	return "custom"
}

func (c *custom) Decode(b []byte) (any, error) {
	return string(bytes.TrimSpace(b)), nil
}

func (c *custom) Encode(v any) ([]byte, error) {
	return []byte("custom"), nil
}

func TestSnapshot_WithCustom(t *testing.T) {
	snap := snapshot.New(t)
	snap.Codec("foo", &custom{})
	snap.Codec(1, &custom{})
	snap.Codec(false, &custom{})
}

func TestSnapshot_Struct(t *testing.T) {
	type User struct {
		ID        string
		Name      string
		CreatedAt time.Time
	}
	snap := snapshot.New(t)
	snap.Struct(&User{
		ID:        "1",
		Name:      "alice",
		CreatedAt: time.Now(),
	})
	snap.Struct(&User{
		ID:        "2",
		Name:      "bob",
		CreatedAt: time.Now(),
	})
}

func TestSnapshot_WithRegistry(t *testing.T) {
	type Foo struct {
		Foo string `json:"foo"`
		Bar string `json:"bar"`
	}
	type Bar struct {
		Foo string `json:"foo"`
		Bar string `json:"bar"`
	}
	reg := snapshot.NewRegistry()
	reg.Add(Foo{}, snapshot.Mask("foo"))
	reg.Add(Bar{}, snapshot.Mask("bar"))
	foo := Foo{"Foo", "Foo"}
	bar := Bar{"Bar", "Bar"}
	foop := &Foo{"Foo", "Foo"}
	barp := &Bar{"Bar", "Bar"}

	snap := snapshot.New(t, snapshot.Registry(reg))
	snap.JSON(foo)
	snap.JSON(bar)
	snap.JSON(foop)
	snap.JSON(barp)
}
