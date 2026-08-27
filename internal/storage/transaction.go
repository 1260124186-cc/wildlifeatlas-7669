package storage

import (
	"context"
	"example.com/wildlifeatlas/internal/domain"
)

type Transaction struct {
	store   *MemoryStore
	pending []domain.Observation
	closed  bool
}

func Begin(store *MemoryStore) *Transaction { return &Transaction{store: store} }
func (tx *Transaction) Put(ctx context.Context, item domain.Observation) error {
	if tx.closed {
		return domain.Conflict("transaction closed")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	tx.pending = append(tx.pending, domain.CloneObservation(item))
	return nil
}
func (tx *Transaction) Commit(ctx context.Context) error {
	if tx.closed {
		return domain.Conflict("transaction closed")
	}
	defer func() { tx.closed = true }()
	for _, item := range tx.pending {
		if err := tx.store.Save(ctx, item); err != nil {
			return err
		}
	}
	return nil
}
func (tx *Transaction) Rollback() { tx.pending = nil; tx.closed = true }
