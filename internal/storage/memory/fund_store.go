package memory

import (
	"context"
	"fmt"
	"sync"

	"github.com/JessBellon/augment-funds/internal/common"
	"github.com/JessBellon/augment-funds/internal/domain"
)

// Compile-time check ensuring FundStore implements domain.FundRepository.
var _ domain.FundRepository = (*FundStore)(nil)

// FundStore is a thread-safe in-memory implementation of domain.FundRepository.
type FundStore struct {
	mu      sync.RWMutex
	funds   map[string]domain.Fund
	counter int
}

// NewFundStore initializes an empty in-memory FundStore.
func NewFundStore() *FundStore {
	return &FundStore{
		funds: make(map[string]domain.Fund),
	}
}

// NextID returns the next sequential fund identifier.
func (s *FundStore) NextID(_ context.Context) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.counter++

	return fmt.Sprintf("fund_%d", s.counter), nil
}

// Save stores or overwrites a Fund by its ID.
func (s *FundStore) Save(_ context.Context, f domain.Fund) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.funds[f.ID] = f

	return nil
}

// Get retrieves a Fund by ID or returns a SlugError when not found.
func (s *FundStore) Get(_ context.Context, id string) (domain.Fund, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	f, ok := s.funds[id]
	if !ok {
		return domain.Fund{}, common.NewSlugError(
			fmt.Sprintf("fund %q not found", id),
			"fund-not-found",
		)
	}

	return f, nil
}
