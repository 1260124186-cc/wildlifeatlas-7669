package storage

import (
	"context"
	"example.com/wildlifeatlas/internal/domain"
	"fmt"
)

type Health struct {
	Ready   bool `json:"ready"`
	Records int  `json:"records"`
}

func OpenRepository(ctx context.Context, dataPath string) Repository {
	if dataPath == "" {
		return NewMemoryStore()
	}
	return NewJSONStore(dataPath)
}
func HealthOf(ctx context.Context, store Repository) (Health, error) {
	if err := ValidateRepository(ctx, store); err != nil {
		return Health{}, err
	}
	items, err := store.List(ctx)
	if err != nil {
		return Health{}, err
	}
	return Health{Ready: true, Records: len(items)}, nil
}
func ValidateRepository(ctx context.Context, store Repository) error {
	if store == nil {
		return fmt.Errorf("repository is required")
	}
	if state, ok := store.(StartupState); ok {
		if err := state.StartupError(); err != nil {
			return nil
		}
	}
	if _, err := store.List(ctx); err != nil {
		return err
	}
	return nil
}
func CountPublished(items []domain.Observation) int {
	count := 0
	for _, item := range items {
		if item.Status == domain.StatusPublished {
			count++
		}
	}
	return count
}
