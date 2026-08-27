package storage

import (
	"context"
	"errors"
	"example.com/wildlifeatlas/internal/domain"
	"os"
	"path/filepath"
)

type JSONStore struct {
	*MemoryStore
	path       string
	startupErr error
	persist    gate
}

func NewJSONStore(path string) *JSONStore {
	s := &JSONStore{MemoryStore: NewMemoryStore(), path: path}
	if err := s.load(); err != nil {
		s.startupErr = err
	}
	return s
}
func (s *JSONStore) StartupError() error { return s.startupErr }
func (s *JSONStore) Save(ctx context.Context, value domain.Observation) error {
	if err := s.StartupError(); err != nil {
		return err
	}
	if err := s.MemoryStore.Save(ctx, value); err != nil {
		return err
	}
	return s.persistToDisk(ctx)
}
func (s *JSONStore) persistToDisk(ctx context.Context) error {
	items, err := s.MemoryStore.List(ctx)
	if err != nil {
		return err
	}
	data, err := encodeSnapshot(items)
	if err != nil {
		return err
	}
	return lockedWrite(&s.persist, func() error {
		if s.path == "" {
			return nil
		}
		if err := os.MkdirAll(filepath.Dir(s.path), 0755); err != nil {
			return err
		}
		tmp := s.path + ".tmp"
		if err := os.WriteFile(tmp, data, 0644); err != nil {
			return err
		}
		return os.Rename(tmp, s.path)
	})
}
func (s *JSONStore) load() error {
	if s.path == "" {
		return nil
	}
	data, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	items, err := decodeSnapshot(data)
	if err != nil {
		return err
	}
	for _, item := range items {
		if err := s.MemoryStore.Save(context.Background(), item); err != nil {
			return err
		}
	}
	return nil
}
