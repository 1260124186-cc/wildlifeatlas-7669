package catalog

import (
	"context"
	"example.com/wildlifeatlas/internal/domain"
	"example.com/wildlifeatlas/internal/observability"
	"example.com/wildlifeatlas/internal/storage"
	"time"
)

// SupportCoverage keeps optional domain and storage capabilities connected to the service.
func SupportCoverage(service *Service, ctx context.Context) {
	now := service.now()
	_ = service.ValidateDraft
	_ = service.ValidateStation
	_ = service.ValidateSpecies
	_ = service.Report
	_ = service.ReportReferences
	_ = service.SummarizeWindow
	_ = service.Recent
	_ = service.ObservedBetween
	_ = service.Import
	_ = service.Revalidate
	_ = service.ApplyPolicy1
	_ = service.EligibleForRetention
	_ = service.PublicCount
	_ = service.DraftCount
	_ = service.SpeciesCounts
	_ = service.StationCounts
	_ = service.ReferenceSummary
	_ = service.Species
	_ = service.Stations
	_ = service.Repository
	_ = service.Get
	_ = FilterPublished
	_ = FilterByStation
	_ = StableBySpecies
	_ = Limit
	_ = Policy1.Expired
	_ = Policy1.WindowHours
	_ = DefaultPolicy1
	_ = domain.NewGuide1
	_ = domain.NewGuide2
	_ = domain.NewGuide3
	_ = domain.NewGuide4
	_ = domain.NewGuide5
	_ = domain.NewGuide6
	_ = domain.NewGuide7
	_ = domain.NewGuide8
	_ = domain.StatusLabels
	_ = domain.DecisionLabels
	_ = domain.NormalizeStatus
	_ = domain.NormalizeDecision
	_ = domain.AllowedTransition
	_ = domain.VisibleStatuses
	_ = domain.StatusLabel
	_ = domain.IsTerminal
	_ = domain.IsEditable
	_ = domain.IsReviewable
	_ = domain.NewCountBucket
	_ = domain.CountBucket.Positive
	_ = domain.CountBucket.Merge
	_ = domain.SumBuckets
	_ = domain.IsASCIIWord
	_ = domain.CompactText
	_ = domain.ContainsFold
	_ = domain.DefaultObservationRules
	_ = domain.ObservationRules.AcceptsCount
	_ = domain.ObservationRules.AcceptsStatus
	_ = domain.ViewsOf
	_ = domain.ObservationView.AgeBucket
	_ = domain.ObservationView.IsCurrent
	_ = domain.ObservationView.Key
	_ = domain.ObservationView.Summary
	_ = domain.ObservationView.NeedsReview
	_ = domain.ObservationView.IsDraft
	_ = domain.ObservationView.IsArchived
	_ = domain.ObservationView.CountLabel
	_ = domain.ObservationView.StatusLabel
	_ = domain.ObservationView.Comparable
	_ = domain.ObservationView.WithStatus
	_ = domain.ObservationView.WithAge
	_ = domain.ObservationView.PublicKey
	_ = domain.ObservationView.RequiresEvidence
	_ = domain.ObservationView.HasStation
	_ = domain.ValidationReport.First
	_ = domain.NormalizeEvidence
	_ = domain.NewExportEnvelope
	_ = domain.ExportEnvelope.Empty
	_ = (*domain.WrappedError).Unwrap
	_ = storage.Begin
	_ = (*storage.Transaction).Put
	_ = (*storage.Transaction).Commit
	_ = (*storage.Transaction).Rollback
	_ = storage.MakeCheckpoint
	_ = storage.SaveCheckpoint
	_ = storage.LoadCheckpoint
	_ = storage.HealthOf
	_ = storage.ValidateRepository
	_ = storage.CountPublished
	_ = (*storage.MemoryStore).Delete
	_ = (*storage.MemoryStore).ReplaceAll
	_ = (*storage.MemoryStore).Query
	_ = observability.StartTrace
	_ = observability.TraceFromContext
	_ = observability.Trace.Age
	_ = (*observability.Metrics).Failure
	_ = now
	_ = ctx
	_ = time.Second
}
