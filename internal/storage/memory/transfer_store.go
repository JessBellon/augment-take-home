package memory

import (
	"context"
	"fmt"
	"slices"
	"sync"

	"github.com/JessBellon/augment-funds/internal/domain"
)

// Compile-time check ensuring TransferStore implements domain.TransferRepository.
var _ domain.TransferRepository = (*TransferStore)(nil)

// TransferStore is a thread-safe in-memory implementation of domain.TransferRepository.
type TransferStore struct {
	mu        sync.RWMutex
	transfers map[string][]domain.Transfer
	counter   int
}

// NewTransferStore initializes an empty in-memory TransferStore.
func NewTransferStore() *TransferStore {
	return &TransferStore{
		transfers: make(map[string][]domain.Transfer),
	}
}

// NextID returns the next sequential transfer identifier.
func (s *TransferStore) NextID(_ context.Context) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.counter++

	return fmt.Sprintf("transfer_%d", s.counter), nil
}

// ListByFundID returns a shallow copy of all transfers recorded for fundID.
func (s *TransferStore) ListByFundID(_ context.Context, fundID string) ([]domain.Transfer, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return slices.Clone(s.transfers[fundID]), nil
}

// RecordTransfer atomically passes a snapshot of existing transfers for fundID to fn,
// appending the returned Transfer if fn succeeds.
func (s *TransferStore) RecordTransfer(
	_ context.Context,
	fundID string,
	fn func(existing []domain.Transfer) (domain.Transfer, error),
) (domain.Transfer, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	existing := slices.Clone(s.transfers[fundID])

	transfer, err := fn(existing)
	if err != nil {
		return domain.Transfer{}, err
	}

	s.transfers[fundID] = append(s.transfers[fundID], transfer)

	return transfer, nil
}
