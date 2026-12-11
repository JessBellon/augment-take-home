package augment

import (
	"context"
	"errors"
	"fmt"

	"github.com/JessBellon/augment-funds/common"
)

type Service struct {
	FS interface {
		Save(f Fund)
		NextID() string
		Get(id string) Fund
	}
	TS interface {
		NextID() string
		Save(t Transfer)
		GetTransfersForFund(fundID string) []Transfer
	}
}

var ErrMissingFund = errors.New("no fund with given ID")

func (s Service) GetCapTable(ctx context.Context, fundID string) (map[string]int, error) {
	fund := s.FS.Get(fundID)
	if fund == (Fund{}) {
		return nil, common.NewIncorrectInputError(
			fmt.Sprintf("fund with id '%s' does not exist", fundID),
			"cap-table-missing-fund")
	}
	ct := make(map[string]int)
	txs := s.ListTransfers(ctx, fund.ID)
	ct[fund.Name] = fund.TotalShares // initially, the company owns all shares
	for _, tx := range txs {
		diff := tx.NumShares
		ct[tx.From] -= diff
		ct[tx.To] += diff
	}

	return ct, nil
}
