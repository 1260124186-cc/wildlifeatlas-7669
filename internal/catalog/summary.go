package catalog

import (
	"context"
	"example.com/wildlifeatlas/internal/domain"
	"sort"
)

type SpeciesCount struct {
	Name  string `json:"species"`
	Count int    `json:"count"`
}

func (s *Service) SpeciesCounts(ctx context.Context) ([]SpeciesCount, error) {
	items, err := s.PublicSearch(ctx, domain.Filter{})
	if err != nil {
		return nil, err
	}
	counts := map[string]int{}
	for _, item := range items {
		counts[item.Species] += item.Count
	}
	out := make([]SpeciesCount, 0, len(counts))
	for name, count := range counts {
		out = append(out, SpeciesCount{Name: name, Count: count})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}
func (s *Service) StationCounts(ctx context.Context) (map[string]int, error) {
	items, err := s.PublicSearch(ctx, domain.Filter{})
	if err != nil {
		return nil, err
	}
	out := map[string]int{}
	for _, item := range items {
		out[item.Station] += item.Count
	}
	return out, nil
}
