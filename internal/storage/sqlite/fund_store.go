package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/JessBellon/augment-funds/internal/common"
	"github.com/JessBellon/augment-funds/internal/domain"
	sqlitedb "github.com/JessBellon/augment-funds/internal/storage/sqlite/db"
)

var _ domain.FundRepository = (*FundStore)(nil)

// FundStore persists funds using the sqlc-generated SQLite queries.
type FundStore struct {
	queries *sqlitedb.Queries
}

// NewFundStore constructs a SQLite fund repository.
func NewFundStore(db *sql.DB) *FundStore {
	return &FundStore{queries: sqlitedb.New(db)}
}

func (s *FundStore) Save(ctx context.Context, fund domain.Fund) error {
	err := s.queries.CreateFund(ctx, sqlitedb.CreateFundParams{
		ID:          string(fund.ID),
		Name:        fund.Name,
		TotalShares: int64(fund.TotalShares),
	})
	if err != nil {
		return fmt.Errorf("save fund: %w", err)
	}

	return nil
}

func (s *FundStore) Get(ctx context.Context, id domain.FundID) (domain.Fund, error) {
	row, err := s.queries.GetFund(ctx, string(id))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.Fund{}, common.NewSlugError(
				fmt.Sprintf("fund %q not found", id),
				"fund-not-found",
			)
		}

		return domain.Fund{}, fmt.Errorf("get fund: %w", err)
	}

	return domain.Fund{
		ID:          domain.FundID(row.ID),
		Name:        row.Name,
		TotalShares: int(row.TotalShares),
	}, nil
}
