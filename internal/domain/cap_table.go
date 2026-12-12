package domain

import (
	"time"

	"github.com/JessBellon/augment-funds/internal/common"
)

// CapTable maps each shareholder's name to their current ownership row.
type CapTable map[string]CapTableRow

// CapTableRow represents a single owner's share balance and most recent transaction time.
type CapTableRow struct {
	Owner         string
	Shares        int
	LastTimestamp time.Time
}

// NewCapTableFromTransfers replays transfers chronologically against a fund's initial share pool.
func NewCapTableFromTransfers(f Fund, ts []Transfer) (CapTable, error) {
	ct := make(CapTable)

	// Initially, the fund itself holds all authorized shares.
	ct[f.Name] = CapTableRow{
		Owner:         f.Name,
		Shares:        f.TotalShares,
		LastTimestamp: time.Time{},
	}

	for _, t := range ts {
		sender, ok := ct[t.From]
		if !ok || !sender.CanTake(t.NumShares) {
			return nil, common.NewIncorrectInputError(
				"insufficient shares for transfer",
				"transfer-insufficient-shares",
			)
		}

		sender.Shares = sender.Take(t.NumShares)
		sender.LastTimestamp = t.Timestamp
		ct[t.From] = sender

		recipient, ok := ct[t.To]
		if !ok {
			recipient = CapTableRow{Owner: t.To}
		}
		recipient.Shares = recipient.Give(t.NumShares)
		recipient.LastTimestamp = t.Timestamp
		ct[t.To] = recipient
	}

	return ct, nil
}

// CanTransfer reports whether owner holds at least shares in the cap table.
func (ct CapTable) CanTransfer(owner string, shares int) bool {
	if shares < 1 {
		return false
	}
	row, ok := ct[owner]
	if !ok {
		return false
	}

	return row.CanTake(shares)
}

// CanTake reports whether subtracting shares leaves a non-negative balance.
func (r CapTableRow) CanTake(shares int) bool {
	return r.Take(shares) >= 0
}

// Take returns the row's share count reduced by shares.
func (r CapTableRow) Take(shares int) int {
	return r.Shares - shares
}

// Give returns the row's share count increased by shares.
func (r CapTableRow) Give(shares int) int {
	return r.Shares + shares
}
