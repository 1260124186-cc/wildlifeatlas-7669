package storage

import (
	"context"
	"example.com/wildlifeatlas/internal/domain"
)

type lookupResult struct {
	value domain.Observation
	ok    bool
}

type MemoryStore struct {
	gate   gate
	values map[string]domain.Observation
}

func NewMemoryStore() *MemoryStore { return &MemoryStore{values: map[string]domain.Observation{}} }
func (s *MemoryStore) List(ctx context.Context) ([]domain.Observation, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	items := lockedRead(&s.gate, func() []domain.Observation {
		out := make([]domain.Observation, 0, len(s.values))
		for _, v := range s.values {
			out = append(out, domain.CloneObservation(v))
		}
		domain.SortObservations(out)
		return out
	})
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return items, nil
}
func (s *MemoryStore) Get(ctx context.Context, id string) (domain.Observation, error) {
	if err := ctx.Err(); err != nil {
		return domain.Observation{}, err
	}
	result := lockedRead(&s.gate, func() lookupResult {
		v, ok := s.values[id]
		return lookupResult{value: domain.CloneObservation(v), ok: ok}
	})
	if err := ctx.Err(); err != nil {
		return domain.Observation{}, err
	}
	value, ok := result.value, result.ok
	if !ok {
		return domain.Observation{}, domain.NotFound("observation not found")
	}
	return value, nil
}
func (s *MemoryStore) Save(ctx context.Context, value domain.Observation) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return lockedWrite(&s.gate, func() error { s.values[value.ID] = domain.CloneObservation(value); return nil })
}
func (s *MemoryStore) Delete(ctx context.Context, id string) error {
	return lockedWrite(&s.gate, func() error {
		if _, ok := s.values[id]; !ok {
			return domain.NotFound("observation not found")
		}
		delete(s.values, id)
		return nil
	})
}
func (s *MemoryStore) Count(ctx context.Context) (int, error) {
	items, err := s.List(ctx)
	return len(items), err
}
