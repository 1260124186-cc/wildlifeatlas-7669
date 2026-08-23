package storage

import (
	"context"
	"encoding/json"
	"example.com/wildlifeatlas/internal/domain"
	"os"
	"path/filepath"
	"time"
)

type Checkpoint struct {
	At        time.Time
	Total     int
	Published int
}

func MakeCheckpoint(ctx context.Context, store Repository, now time.Time) (Checkpoint, error) {
	items, err := store.List(ctx)
	if err != nil {
		return Checkpoint{}, err
	}
	published := 0
	for _, item := range items {
		if item.Status == domain.StatusPublished {
			published++
		}
	}
	return Checkpoint{At: now.UTC(), Total: len(items), Published: published}, nil
}
func SaveCheckpoint(path string, value Checkpoint) error {
	if path == "" {
		return nil
	}
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}
func LoadCheckpoint(path string) (Checkpoint, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Checkpoint{}, err
	}
	var value Checkpoint
	if err := json.Unmarshal(data, &value); err != nil {
		return Checkpoint{}, err
	}
	return value, nil
}
