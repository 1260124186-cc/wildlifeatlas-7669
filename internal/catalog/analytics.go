package catalog

import (
	"context"
	"example.com/wildlifeatlas/internal/domain"
	"sort"
	"time"
)

type WindowSummary struct {
	Window   domain.TimeWindow `json:"window"`
	Total    int               `json:"total"`
	Species  int               `json:"species"`
	Stations int               `json:"stations"`
}

func (s *Service) SummarizeWindow(ctx context.Context, window domain.TimeWindow) (WindowSummary, error) {
	items, err := s.PublicSearch(ctx, domain.Filter{})
	if err != nil {
		return WindowSummary{}, err
	}
	if !window.Valid() {
		return WindowSummary{}, domain.Validation("invalid time window")
	}
	species := map[string]struct{}{}
	stations := map[string]struct{}{}
	total := 0
	for _, item := range items {
		if window.Contains(item.ObservedAt) {
			total += item.Count
			species[item.Species] = struct{}{}
			stations[item.Station] = struct{}{}
		}
	}
	return WindowSummary{Window: window, Total: total, Species: len(species), Stations: len(stations)}, nil
}
func (s *Service) Recent(ctx context.Context, limit int) ([]domain.Observation, error) {
	if limit <= 0 {
		return nil, domain.Validation("limit must be positive")
	}
	items, err := s.PublicSearch(ctx, domain.Filter{})
	if err != nil {
		return nil, err
	}
	sort.Slice(items, func(i, j int) bool { return items[i].UpdatedAt.After(items[j].UpdatedAt) })
	if len(items) > limit {
		items = items[:limit]
	}
	return items, nil
}
func (s *Service) ObservedBetween(ctx context.Context, start, end time.Time) ([]domain.Observation, error) {
	return s.Search(ctx, domain.Filter{From: &start, To: &end, Status: domain.StatusPublished})
}
