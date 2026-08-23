package catalog

import (
	"context"
	"example.com/wildlifeatlas/internal/domain"
)

func (s *Service) Create(ctx context.Context, input domain.Observation) (domain.Observation, error) {
	input = normalizeObservation(input)
	input.Status = domain.StatusDraft
	if err := s.validateNew(input); err != nil {
		return domain.Observation{}, err
	}
	now := s.now()
	input.ID = s.nextID()
	input.Status = domain.StatusDraft
	input.CreatedAt = now
	input.UpdatedAt = now
	input.Reviews = nil
	if err := ctx.Err(); err != nil {
		return domain.Observation{}, err
	}
	if err := s.repo.Save(ctx, input); err != nil {
		return domain.Observation{}, domain.Wrap(domain.KindConflict, "saving observation", err)
	}
	return input, nil
}
func (s *Service) ValidateDraft(ctx context.Context, id string) error {
	o, err := s.repo.Get(ctx, id)
	if err != nil {
		return err
	}
	return s.validateNew(o)
}
