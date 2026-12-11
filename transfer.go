package augment

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

type Transfer struct {
	ID        string
	From      string
	To        string
	NumShares int
	FundID    string
	Timestamp time.Time
}

type TransferParams struct {
	From      string
	To        string
	NumShares int
	FundID    string
}

func (tp TransferParams) Validate() error {
	if tp.From == "" || tp.To == "" {
		return errors.New("must provide both from and to")
	}
	if tp.From == tp.To {
		return errors.New("cannot transfer from and to the same person")
	}
	if tp.NumShares < 1 {
		return errors.New("must have at least 1 share")
	}
	if tp.FundID == "" {
		return errors.New("must include fund id")
	}
	return nil
}
var ErrNotEnoughSharesToTransfer = errors.New("not enough shares for transfer")
func (s Service) CreateTransfer(ctx context.Context, p TransferParams) (Transfer, error) {
	if err := p.Validate(); err != nil {
		return Transfer{}, fmt.Errorf("%w: %s", ErrInvalidArgument, err)
	}
	cap, err := s.GetCapTable(ctx, p.FundID)
	if err != nil {
		return Transfer{}, err
	}
	if (cap[p.From] - p.NumShares) < 0 {
		return Transfer{}, fmt.Errorf("%w: %w", ErrPrecondition, ErrNotEnoughSharesToTransfer)
	}

	t := Transfer{
		ID:        s.TS.NextID(),
		From:      p.From,
		To:        p.To,
		NumShares: p.NumShares,
		FundID:    p.FundID,
		Timestamp: time.Now().UTC(),
	}
	s.TS.Save(t)
	return t, nil
}

func (s Service) ListTransfers(ctx context.Context, fundID string) []Transfer {
	return s.TS.GetTransfersForFund(fundID)
}

type TransferStore struct {
	lock      *sync.Mutex
	transfers map[string][]Transfer
	counter   int
}

func NewTransferStore() *TransferStore {
	return &TransferStore{
		lock:      &sync.Mutex{},
		transfers: make(map[string][]Transfer),
	}
}

func (s *TransferStore) NextID() string {
	s.lock.Lock()
	defer s.lock.Unlock()
	s.counter += 1
	return fmt.Sprintf("transfer_%d", s.counter)
}

func (s *TransferStore) Save(t Transfer) {
	s.lock.Lock()
	defer s.lock.Unlock()

	existing := s.transfers[t.FundID]
	s.transfers[t.FundID] = append(existing, t)

}
func (s *TransferStore) Get(id string) Transfer {
	s.lock.Lock()
	defer s.lock.Unlock()

	for _, transfers := range s.transfers {
		for _, transfer := range transfers {
			if transfer.ID == id {
				return transfer
			}
		}
	}
	return Transfer{}
}

func (s *TransferStore) GetTransfersForFund(fundID string) []Transfer {
	s.lock.Lock()
	defer s.lock.Unlock()
	return s.transfers[fundID]
}
