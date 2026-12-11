package augment

import (
	"context"
	"fmt"
	"sync"

	"github.com/JessBellon/augment-funds/common"
)

type Fund struct {
	ID          string
	Name        string
	TotalShares int
}

type FundParams struct {
	Name        string
	TotalShares int
}

func (fp FundParams) Validate() error {
	if fp.Name == "" {
		return common.NewIncorrectInputError(
			"must provide fund name",
			"fund-missing-name")
	}
	if fp.TotalShares < 1 {
		return common.NewIncorrectInputError(
			"must have at least one share",
			"fund-invalid-total-shares")
	}

	return nil
}

func (s Service) NewFund(_ context.Context, p FundParams) (Fund, error) {
	if err := p.Validate(); err != nil {
		return Fund{}, err
	}
	f := Fund{
		ID:          s.FS.NextID(),
		Name:        p.Name,
		TotalShares: p.TotalShares,
	}
	s.FS.Save(f)

	return s.FS.Get(f.ID), nil
}

type FundStore struct {
	funds   map[string]Fund
	lock    *sync.RWMutex
	counter int
}

func NewFundStore() *FundStore {
	return &FundStore{
		funds: make(map[string]Fund),
		lock:  &sync.RWMutex{},
	}
}

func (s *FundStore) NextID() string {
	s.lock.Lock()
	defer s.lock.Unlock()
	s.counter++

	return fmt.Sprintf("fund_%d", s.counter)
}

func (s *FundStore) Save(f Fund) {
	s.lock.Lock()
	defer s.lock.Unlock()
	s.funds[f.ID] = f
}

func (s *FundStore) Get(id string) Fund {
	s.lock.RLock()
	defer s.lock.RUnlock()

	return s.funds[id]
}
