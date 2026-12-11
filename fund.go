package augment

import (
	"context"
	"errors"
	"fmt"
	"sync"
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
		return errors.New("must provide fund name")
	}
	if fp.TotalShares < 1 {
		return errors.New("must have at least 1 share")
	}
	return nil
}

func (s Service) NewFund(ctx context.Context, p FundParams) (Fund, error) {
	if err := p.Validate(); err != nil {
		return Fund{}, fmt.Errorf("%w: %s", ErrInvalidArgument, err)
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
	s.counter += 1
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
