package domain

import (
	"context"
	"uuid"

	"github.com/JessBellon/augment-funds/internal/common"
)

// Fund represents a company with a fixed number of total shares.
type Fund struct {
	ID          FundID
	Name        string
	TotalShares int
}
type FundID string

func NewFundID() FundID {
	return FundID(uuid.New().String())
}

// NewFund enforces business invariants so an invalid Fund can never be constructed.
func NewFund(id FundID, name string, totalShares int) (Fund, error) {
	if id == "" {
		return Fund{}, common.NewIncorrectInputError(
			"must provide fund id",
			"fund-missing-id",
		)
	}
	if name == "" {
		return Fund{}, common.NewIncorrectInputError(
			"must provide fund name",
			"fund-missing-name",
		)
	}
	if totalShares < 1 {
		return Fund{}, common.NewIncorrectInputError(
			"must have at least one share",
			"fund-invalid-total-shares",
		)
	}

	return Fund{
		ID:          id,
		Name:        name,
		TotalShares: totalShares,
	}, nil
}

// FundRepository defines the persistence contract implemented by internal/infrastructure.
type FundRepository interface {
	Save(ctx context.Context, f Fund) error
	Get(ctx context.Context, id FundID) (Fund, error)
}
