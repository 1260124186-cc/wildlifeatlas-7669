package catalog

import (
	"context"
	"example.com/wildlifeatlas/internal/domain"
	"fmt"
)

type ImportResult struct {
	Created  int
	Rejected int
	Errors   []string
}

func (s *Service) Import(ctx context.Context, inputs []domain.Observation) (ImportResult, error) {
	result := ImportResult{Errors: []string{}}
	for index, input := range inputs {
		if _, err := s.Create(ctx, input); err != nil {
			result.Rejected++
			result.Errors = append(result.Errors, fmt.Sprintf("row %d: %v", index+1, err))
			continue
		}
		result.Created++
	}
	return result, nil
}
func (s *Service) Revalidate(ctx context.Context, id string) error {
	item, err := s.Get(ctx, id)
	if err != nil {
		return err
	}
	if err := s.validateNew(item); err != nil {
		return err
	}
	return nil
}
