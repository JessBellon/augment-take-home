package augment

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/JessBellon/augment-funds/common"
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
	if tp.From == "" {
		return common.NewIncorrectInputError(
			fmt.Sprintf("invalid input (from) '%s'", tp.From),
			"transfer-missing-from")
	}
	if tp.To == "" {
		return common.NewIncorrectInputError(
			fmt.Sprintf("invalid input (to) '%s'", tp.To),
			"transfer-missing-to")
	}
	if tp.From == tp.To {
		return common.NewIncorrectInputError(
			fmt.Sprintf("from and to cannot be the same '%s'", tp.To),
			"invalid-transfer")
	}
	if tp.NumShares < 1 {
		return common.NewIncorrectInputError(
			fmt.Sprintf("invalid input (num shares) '%d'", tp.NumShares),
			"invalid-shares")
	}
	if tp.FundID == "" {
		return common.NewIncorrectInputError(
			"must include fund id",
			"transfer-missing-fund-id")
	}

	return nil
}

func (s Service) CreateTransfer(ctx context.Context, p TransferParams) (Transfer, error) {
	if err := p.Validate(); err != nil {
		return Transfer{}, err
	}
	capTable, err := s.GetCapTable(ctx, p.FundID)
	if err != nil {
		return Transfer{}, err
	}
	if fromRow := capTable[p.From]; !fromRow.CanTake(p.NumShares) {
		return Transfer{},
			common.NewSlugError("not enough shares for transfer", "too-few-shares")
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

func (s Service) ListTransfers(_ context.Context, fundID string) []Transfer {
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
	s.counter++

	return fmt.Sprintf("transfer_%d", s.counter)
}

func (s *TransferStore) Save(t Transfer) {
	s.lock.Lock()
	defer s.lock.Unlock()

	existing := s.transfers[t.FundID]
	s.transfers[t.FundID] = append(existing, t)
}

func (s *TransferStore) GetTransfersForFund(fundID string) []Transfer {
	s.lock.Lock()
	defer s.lock.Unlock()

	return s.transfers[fundID]
}
