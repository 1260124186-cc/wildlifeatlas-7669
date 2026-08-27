package storage

import (
	"context"
	"example.com/wildlifeatlas/internal/domain"
)

type Repository interface {
	List(context.Context) ([]domain.Observation, error)
	Get(context.Context, string) (domain.Observation, error)
	Save(context.Context, domain.Observation) error
}

// StartupState is implemented by repositories that finish initialization lazily.
type StartupState interface {
	StartupError() error
}
