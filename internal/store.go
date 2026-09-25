package internal

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"golang.org/x/tools/txtar"
)

var _ Store = (*InMemoryStore)(nil)

type InMemoryStore struct {
	Offset      int
	Source      []Source
	Destination []Source
}

func NewInMemoryStore() *InMemoryStore {
	return &InMemoryStore{}
}

func (s *InMemoryStore) Read() (Source, bool) {
	if s.Offset < len(s.Source) {
		defer func() {
			s.Offset++
		}()
		return s.Source[s.Offset], true
	}

	return Source{}, false
}

func (s *InMemoryStore) Write(src Source) {
	s.Destination = append(s.Destination, src)
}

var _ Store = (*TxtarStore)(nil)

type TxtarStore struct {
	File        string
	Source      *txtar.Archive
	Destination *txtar.Archive
	Offset      int
}

func NewTxtarStore(file string) (*TxtarStore, error) {
	err := os.MkdirAll(filepath.Dir(file), 0o755)
	if err != nil {
		return nil, err
	}

	// Init runner from history.
	destination := new(txtar.Archive)
	source, err := txtar.ParseFile(file)
	if errors.Is(err, os.ErrNotExist) {
		source = new(txtar.Archive)
		destination.Comment = fmt.Appendf(nil, "Created %s", time.Now().Format(time.DateTime))
	} else if err != nil {
		return nil, err
	} else {
		destination.Comment = source.Comment
	}

	return &TxtarStore{
		File:        file,
		Source:      source,
		Destination: destination,
	}, nil
}

func (s *TxtarStore) Write(src Source) {
	s.Destination.Files = append(s.Destination.Files, txtar.File{
		Name: src.Name,
		Data: src.Data,
	})
}

func (s *TxtarStore) Read() (Source, bool) {
	if s.Offset < len(s.Source.Files) {
		defer func() {
			s.Offset++
		}()

		f := s.Source.Files[s.Offset]
		return Source{
			Name: f.Name,
			Data: f.Data,
		}, true
	}
	return Source{}, false
}

func (s *TxtarStore) Save() error {
	return os.WriteFile(s.File, txtar.Format(s.Destination), 0o644)
}
