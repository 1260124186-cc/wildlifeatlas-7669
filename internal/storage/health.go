package storage

import (
	"context"
	"example.com/wildlifeatlas/internal/domain"
)

type Health struct {
	Ready   bool `json:"ready"`
	Records int  `json:"records"`
}

func HealthOf(ctx context.Context, store Repository) (Health, error) {
	items, err := store.List(ctx)
	if err != nil {
		return Health{}, err
	}
	return Health{Ready: true, Records: len(items)}, nil
}
func ValidateRepository(ctx context.Context, store Repository) error {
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
