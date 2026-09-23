package internal

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"golang.org/x/tools/txtar"
)

type TxtarStore struct {
	archive *txtar.Archive
	loaded  int
	offset  int
}

var _ Store[txtar.File] = (*TxtarStore)(nil)

func NewTxtarStore() *TxtarStore {
	archive := new(txtar.Archive)
	archive.Comment = fmt.Appendf(nil, "Created %s", time.Now().Format(time.DateTime))

	return &TxtarStore{
		archive: archive,
	}
}

func (s *TxtarStore) SetOffset(offset int) {
	s.offset = offset
	s.loaded = len(s.archive.Files)
}

func (s *TxtarStore) Archive() *txtar.Archive {
	return s.archive
}

func (s *TxtarStore) SetArchive(archive *txtar.Archive) {
	s.archive = archive
	s.loaded = len(archive.Files)
	s.offset = 0
}

func (s *TxtarStore) Read(file string) error {
	err := os.MkdirAll(filepath.Dir(file), 0o755)
	if err != nil {
		return err
	}

	// Init runner from history.
	archive, err := txtar.ParseFile(file)
	if err == nil {
		s.SetArchive(archive)
	}
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

func (s *TxtarStore) Write(file string) error {
	if s.loaded == s.offset {
		return nil
	}
	return os.WriteFile(file, txtar.Format(s.archive), 0o644)
}

func (s *TxtarStore) CompareOrStore(curr txtar.File, cmp func(prev, curr txtar.File) error) error {
	if s.offset < s.loaded {
		prev := s.archive.Files[s.offset]
		s.offset++
		if err := cmp(prev, curr); err != nil {
			return err
		}
		return nil
	}
	s.archive.Files = append(s.archive.Files, curr)
	s.offset = len(s.archive.Files)
	return nil
}
