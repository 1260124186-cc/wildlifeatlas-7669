package storage

import (
	"context"
	"example.com/wildlifeatlas/internal/domain"
	"time"
)

func Seed(store Repository, now time.Time) error {
	items := []domain.Observation{{ID: "seed-000001", Species: "Parus major", CommonName: "大山雀", Station: "cedar-ridge", ObservedAt: now.Add(-48 * time.Hour), Count: 2, Summary: "Two birds calling from the cedar canopy", Evidence: []string{"field-note-1"}, Status: domain.StatusPublished, CreatedAt: now.Add(-48 * time.Hour), UpdatedAt: now.Add(-47 * time.Hour)}}
	for _, item := range items {
		if err := store.Save(context.Background(), item); err != nil {
			return err
		}
	}
	return nil
}
