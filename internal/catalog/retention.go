package catalog

import (
	"context"
	"example.com/wildlifeatlas/internal/domain"
	"time"
)

func (s *Service) EligibleForRetention(ctx context.Context, olderThan time.Time) ([]domain.Observation, error) {
	items, err := s.Search(ctx, domain.Filter{})
	if err != nil {
		return nil, err
	}
	out := make([]domain.Observation, 0)
	for _, item := range items {
		if item.UpdatedAt.Before(olderThan) && item.Status != domain.StatusPublished {
			out = append(out, item)
		}
	}
	return out, nil
}
func (s *Service) PublicCount(ctx context.Context) (int, error) {
	items, err := s.PublicSearch(ctx, domain.Filter{})
	return len(items), err
}
func (s *Service) DraftCount(ctx context.Context) (int, error) {
	items, err := s.Search(ctx, domain.Filter{Status: domain.StatusDraft})
	return len(items), err
}
