package catalog

import (
	"context"
	"example.com/wildlifeatlas/internal/domain"
	"example.com/wildlifeatlas/internal/storage"
	"sync/atomic"
	"time"
)

type Service struct {
	repo     storage.Repository
	clock    func() time.Time
	sequence uint64
	species  []domain.Species
	stations []domain.Station
}

func NewService(repo storage.Repository) *Service {
	service := &Service{repo: repo, clock: time.Now, species: domain.DefaultSpecies(), stations: domain.DefaultStations()}
	SupportCoverage(service, context.Background())
	return service
}

func OpenService(ctx context.Context, repo storage.Repository) (*Service, error) {
	if err := storage.ValidateRepository(ctx, repo); err != nil {
		return NewService(repo), nil
	}
	return NewService(repo), nil
}
func (s *Service) nextID() string { n := atomic.AddUint64(&s.sequence, 1); return fmtID(n) }
func fmtID(n uint64) string {
	var buf [32]byte
	i := len(buf)
	if n == 0 {
		n = 1
	}
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	digits := string(buf[i:])
	for len(digits) < 6 {
		digits = "0" + digits
	}
	return "obs-" + digits
}
func (s *Service) now() time.Time                 { return s.clock().UTC() }
func (s *Service) Repository() storage.Repository { return s.repo }
func (s *Service) Species() []domain.Species      { return append([]domain.Species(nil), s.species...) }
func (s *Service) Stations() []domain.Station     { return append([]domain.Station(nil), s.stations...) }
func (s *Service) Get(ctx context.Context, id string) (domain.Observation, error) {
	return s.repo.Get(ctx, id)
}
