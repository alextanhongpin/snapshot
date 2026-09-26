package snapshot_test

import (
	"bytes"
	"encoding/json"
	"io"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/alextanhongpin/snapshot"
)

func TestMain(m *testing.M) {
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
		Name      string
		Age       int
		Married   bool
		Password  string
		CreatedAt time.Time
	}
	s := snapshot.New(t,
		snapshot.IgnoreFields(User{}, "CreatedAt"),
	)
	u := &User{
		Name:      "john",
		Age:       30,
		Married:   true,
		Password:  "1234",
		CreatedAt: time.Now(),
	}
	s.YAML(u)
	s.YAMLSchema(u)
}

func TestSnapshot_IgnoreTypes(t *testing.T) {
	type User struct {
		ID uuid.UUID `json:"id"`
	}
	snap := snapshot.New(t, snapshot.IgnoreTypes(uuid.UUID{}))
	snap.JSON(&User{
		ID: uuid.NewV7(),
	})
	snap.JSONSchema(User{
		ID: uuid.NewV7(),
	})
}

func TestSnapshot_IgnoreFields(t *testing.T) {
	type Friend struct {
		ID int `json:"id"`
	}
	type User struct {
		ID      int       `json:"id"`
		Friends []*Friend `json:"friends"`
	}
	s := snapshot.New(t,
		snapshot.IgnoreFields(User{}, "ID"),
		snapshot.IgnoreFields(Friend{}, "ID"),
	)
	s.JSON(&User{
		ID:      rand.IntN(1000),
		Friends: []*Friend{{ID: rand.IntN(1000)}, {ID: rand.IntN(1000)}},
	})
}

func TestSnapshot_Filter(t *testing.T) {
	s := snapshot.New(t, snapshot.Filter(`(The password is)\s+(\w+)`, "$1 [REDACTED]"))
	s.JSON("The password is 123456")
}

func TestSnapshot_HTTPDynamicContentLength(t *testing.T) {
	body := strings.Repeat("foo", rand.IntN(10))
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
		snapshot.IgnoreFields(snapshot.Request{}, "Body"),
		snapshot.IgnoreFields(snapshot.Response{}, "Body"),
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
		ID:       rand.IntN(1000),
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
		// The http request body will be unmarshaled as map[string]any.
		snapshot.IgnoreMapEntries("id", "created"),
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

func (c *custom) Decode(b []byte, v any) error {
	return snapshot.SetAny(v, string(bytes.TrimSpace(b)))
}

func (c *custom) Encode(v any) ([]byte, error) {
	return []byte("custom"), nil
}

func (c *custom) Ext() string {
	return ".custom"
}

func TestSnapshot_Custom(t *testing.T) {
	codec := snapshot.DefaultCodec()
	codec["custom"] = new(custom)
	snap := snapshot.New(t, snapshot.Codec(codec))
	snap.Snap("custom", "foo")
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

func TestSnapshot_SetOptions(t *testing.T) {
	type User struct {
		ID int
	}
	snapshot.SetOptions(snapshot.IgnoreFields(User{}, "ID"))
	snap := snapshot.New(t)
	snap.JSON(&User{
		ID: rand.IntN(1000),
	})
}
