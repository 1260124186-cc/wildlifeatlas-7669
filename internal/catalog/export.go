package catalog

import (
	"context"
	"encoding/json"
	"example.com/wildlifeatlas/internal/domain"
)

type Collection struct {
	Observations []domain.Observation `json:"observations"`
	Total        int                  `json:"total"`
}

func (s *Service) Export(ctx context.Context, filter domain.Filter) ([]byte, error) {
	items, err := s.PublicSearch(context.Background(), filter)
	if err != nil {
		return nil, err
	}
	return json.Marshal(Collection{Observations: items, Total: len(items)})
}
func (s *Service) ExportOne(ctx context.Context, id string) ([]byte, error) {
	item, err := s.repo.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if !item.IsVisible() {
		return nil, domain.InvalidState("observation is not published")
	}
	return json.Marshal(item)
}
