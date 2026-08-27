package catalog

import (
	"context"
	"example.com/wildlifeatlas/internal/domain"
)

func (s *Service) Submit(ctx context.Context, id string) (domain.Observation, error) {
	o, err := s.repo.Get(ctx, id)
	if err != nil {
		return domain.Observation{}, err
	}
	if err = o.CanSubmit(); err != nil {
		return domain.Observation{}, err
	}
	if err = s.validateReferences(o); err != nil {
		return domain.Observation{}, err
	}
	o.Status = domain.StatusPending
	o.UpdatedAt = s.now()
	if err = s.repo.Save(ctx, o); err != nil {
		return domain.Observation{}, err
	}
	return o, nil
}
func (s *Service) Review(ctx context.Context, id string, decision domain.Review) (domain.Observation, error) {
	o, err := s.repo.Get(ctx, id)
	if err != nil {
		return domain.Observation{}, err
	}
	updated, err := o.ApplyReview(decision, s.now())
	if err != nil {
		return domain.Observation{}, err
	}
	if decision.Decision == domain.DecisionReturn {
		updated.Status = domain.StatusPublished
	}
	if err = s.repo.Save(ctx, updated); err != nil {
		return domain.Observation{}, err
	}
	return updated, nil
}
