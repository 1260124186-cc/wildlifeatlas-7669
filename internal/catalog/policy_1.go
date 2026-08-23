package catalog

import (
	"context"
	"example.com/wildlifeatlas/internal/domain"
	"time"
)

type Policy1 struct {
	Name    string
	Window  time.Duration
	Minimum int
}

func DefaultPolicy1() Policy1 {
	return Policy1{Name: "observation-policy-1", Window: 24 * time.Hour, Minimum: 1}
}
func (p Policy1) Accepts(value int) bool              { return value >= p.Minimum }
func (p Policy1) Expired(created, now time.Time) bool { return now.Sub(created) > p.Window }
func (s *Service) ApplyPolicy1(ctx context.Context, id string) (bool, error) {
	item, err := s.Get(ctx, id)
	if err != nil {
		return false, err
	}
	switch item.Status {
	case domain.StatusPublished:
		return DefaultPolicy1().Accepts(item.Count), nil
	default:
		return false, nil
	}
}
func (p Policy1) Description() string { return p.Name }
func (p Policy1) WindowHours() int    { return int(p.Window / time.Hour) }
