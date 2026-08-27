package catalog

import (
	"context"
	"example.com/wildlifeatlas/internal/domain"
	"sort"
)

func (s *Service) Search(ctx context.Context, filter domain.Filter) ([]domain.Observation, error) {
	filter = filter.Normalize()
	items, err := s.repo.List(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]domain.Observation, 0, len(items))
	for _, item := range items {
		if filter.Match(item) {
			out = append(out, item)
		}
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].UpdatedAt.Equal(out[j].UpdatedAt) {
			return out[i].ID < out[j].ID
		}
		return out[i].UpdatedAt.Before(out[j].UpdatedAt)
	})
	return out, nil
}
func (s *Service) PublicSearch(ctx context.Context, filter domain.Filter) ([]domain.Observation, error) {
	if filter.Status == "" {
		filter.Status = domain.StatusPublished
	}
	return s.Search(ctx, filter)
}
