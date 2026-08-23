package catalog

import (
	"context"
	"example.com/wildlifeatlas/internal/domain"
)

func (s *Service) ReferenceSummary(ctx context.Context) (map[string]any, error) {
	items, err := s.repo.List(ctx)
	if err != nil {
		return nil, err
	}
	return map[string]any{"species": s.Species(), "stations": s.Stations(), "observation_count": len(items)}, nil
}
func (s *Service) ValidateStation(id string) error {
	if _, ok := domain.FindStation(s.stations, id); !ok {
		return domain.NotFound("station not found")
	}
	return nil
}
func (s *Service) ValidateSpecies(name string) error {
	if _, ok := domain.FindSpecies(s.species, name); !ok {
		return domain.NotFound("species not found")
	}
	return nil
}
