package memory

import (
	"context"
	"slices"
	"sync"

	"github.com/JessBellon/augment-funds/internal/domain"
)

// Compile-time check ensuring TransferStore implements domain.TransferRepository.
var _ domain.TransferRepository = (*TransferStore)(nil)

// TransferStore is a thread-safe in-memory implementation of domain.TransferRepository.
type TransferStore struct {
	mu        sync.RWMutex
	transfers map[domain.FundID][]domain.Transfer
}

// NewTransferStore initializes an empty in-memory TransferStore.
func NewTransferStore() *TransferStore {
	return &TransferStore{
		transfers: make(map[domain.FundID][]domain.Transfer),
	}
}

// ListByFundID returns a shallow copy of all transfers recorded for fundID.
func (s *TransferStore) ListByFundID(
	_ context.Context,
	id domain.FundID,
) ([]domain.Transfer, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return slices.Clone(s.transfers[id]), nil
}

// RecordTransfer atomically passes a snapshot of existing transfers for fundID to fn,
// appending the returned Transfer if fn succeeds.
func (s *TransferStore) RecordTransfer(
	_ context.Context,
	id domain.FundID,
	fn func(existing []domain.Transfer) (domain.Transfer, error),
) (domain.Transfer, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	existing := slices.Clone(s.transfers[id])

	transfer, err := fn(existing)
	if err != nil {
		return domain.Transfer{}, err
	}

	s.transfers[id] = append(s.transfers[id], transfer)

	return transfer, nil
}
