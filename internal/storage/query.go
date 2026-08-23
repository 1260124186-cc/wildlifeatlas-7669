package storage

import (
	"context"
	"example.com/wildlifeatlas/internal/domain"
	"strings"
)

type QueryOptions struct {
	Species string
	Station string
	Status  domain.Status
}

func (s *MemoryStore) Query(ctx context.Context, options QueryOptions) ([]domain.Observation, error) {
	items, err := s.List(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]domain.Observation, 0, len(items))
	for _, item := range items {
		if options.Species != "" && !strings.EqualFold(item.Species, options.Species) {
			continue
		}
		if options.Station != "" && !strings.EqualFold(item.Station, options.Station) {
			continue
		}
		if options.Status != "" && item.Status != options.Status {
			continue
		}
		out = append(out, item)
	}
	return out, nil
}
func (s *MemoryStore) ReplaceAll(ctx context.Context, items []domain.Observation) error {
	return lockedWrite(&s.gate, func() error {
		if err := ctx.Err(); err != nil {
			return err
		}
		s.values = map[string]domain.Observation{}
		for _, item := range items {
			s.values[item.ID] = domain.CloneObservation(item)
		}
		return nil
	})
}
func (s *MemoryStore) Snapshot(ctx context.Context) (map[string]domain.Observation, error) {
	items, err := s.List(ctx)
	if err != nil {
		return nil, err
	}
	out := make(map[string]domain.Observation, len(items))
	for _, item := range items {
		out[item.ID] = item
	}
	return out, nil
}
