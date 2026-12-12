package domain

import (
	"context"
	"time"

	"github.com/JessBellon/augment-funds/internal/common"
)

// Transfer represents an immutable movement of shares from one owner to another
// within a specific fund at a point in time.
type Transfer struct {
	ID        string
	FundID    string
	From      string
	To        string
	NumShares int
	Timestamp time.Time
}

// NewTransfer enforces business invariants so an invalid Transfer can never be constructed.
func NewTransfer(
	id string,
	fundID string,
	from string,
	to string,
	numShares int,
	timestamp time.Time,
) (Transfer, error) {
	if id == "" {
		return Transfer{}, common.NewIncorrectInputError(
			"must provide transfer id",
			"transfer-missing-id",
		)
	}
	if fundID == "" {
		return Transfer{}, common.NewIncorrectInputError(
			"must provide fund id",
			"transfer-missing-fund-id",
		)
	}
	if from == "" {
		return Transfer{}, common.NewIncorrectInputError(
			"must provide sender",
			"transfer-missing-from",
		)
	}
	if to == "" {
		return Transfer{}, common.NewIncorrectInputError(
			"must provide recipient",
			"transfer-missing-to",
		)
	}
	if from == to {
		return Transfer{}, common.NewIncorrectInputError(
			"sender and recipient must be different",
			"transfer-same-owner",
		)
	}
	if numShares < 1 {
		return Transfer{}, common.NewIncorrectInputError(
			"must transfer at least one share",
			"transfer-invalid-shares",
		)
	}
	if timestamp.IsZero() {
		return Transfer{}, common.NewIncorrectInputError(
			"must provide transfer timestamp",
			"transfer-missing-timestamp",
		)
	}

	return Transfer{
		ID:        id,
		FundID:    fundID,
		From:      from,
		To:        to,
		NumShares: numShares,
		Timestamp: timestamp,
	}, nil
}

// TransferRepository defines the persistence contract for fund share transfers.
type TransferRepository interface {
	NextID(ctx context.Context) (string, error)
	ListByFundID(ctx context.Context, fundID string) ([]Transfer, error)

	// RecordTransfer atomically loads existing transfers for fundID, passes them
	// to fn for balance validation and transfer creation, and persists the result.
	RecordTransfer(
		ctx context.Context,
		fundID string,
		fn func(existing []Transfer) (Transfer, error),
	) (Transfer, error)
}
