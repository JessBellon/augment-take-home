package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/JessBellon/augment-funds/internal/domain"
	sqlitedb "github.com/JessBellon/augment-funds/internal/storage/sqlite/db"
)

var _ domain.TransferRepository = (*TransferStore)(nil)

// TransferStore persists transfers using the sqlc-generated SQLite queries.
type TransferStore struct {
	db      *sql.DB
	queries *sqlitedb.Queries
}

// NewTransferStore constructs a SQLite transfer repository.
func NewTransferStore(db *sql.DB) *TransferStore {
	return &TransferStore{db: db, queries: sqlitedb.New(db)}
}

func (s *TransferStore) ListByFundID(
	ctx context.Context,
	id domain.FundID,
) ([]domain.Transfer, error) {
	rows, err := s.queries.ListTransfersByFundID(ctx, string(id))
	if err != nil {
		return nil, fmt.Errorf("list transfers: %w", err)
	}

	transfers := make([]domain.Transfer, 0, len(rows))
	for _, row := range rows {
		transfer, err := transferFromRow(row)
		if err != nil {
			return nil, err
		}
		transfers = append(transfers, transfer)
	}

	return transfers, nil
}

func (s *TransferStore) RecordTransfer(
	ctx context.Context,
	id domain.FundID,
	fn func(existing []domain.Transfer) (domain.Transfer, error),
) (domain.Transfer, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.Transfer{}, fmt.Errorf("begin transfer transaction: %w", err)
	}
	rollback := func(err error) error {
		rollbackErr := tx.Rollback()
		if rollbackErr != nil && !errors.Is(rollbackErr, sql.ErrTxDone) {
			return errors.Join(err, fmt.Errorf("rollback transfer transaction: %w", rollbackErr))
		}

		return err
	}

	txQueries := s.queries.WithTx(tx)
	rows, err := txQueries.ListTransfersByFundID(ctx, string(id))
	if err != nil {
		return domain.Transfer{}, rollback(fmt.Errorf("list transfers for atomic update: %w", err))
	}

	existing := make([]domain.Transfer, 0, len(rows))
	for _, row := range rows {
		transfer, err := transferFromRow(row)
		if err != nil {
			return domain.Transfer{}, rollback(err)
		}
		existing = append(existing, transfer)
	}

	transfer, err := fn(existing)
	if err != nil {
		return domain.Transfer{}, rollback(err)
	}

	err = txQueries.CreateTransfer(ctx, sqlitedb.CreateTransferParams{
		ID:        transfer.ID,
		FundID:    string(transfer.FundID),
		Sender:    transfer.From,
		Recipient: transfer.To,
		NumShares: int64(transfer.NumShares),
		Timestamp: transfer.Timestamp.Format(time.RFC3339Nano),
	})
	if err != nil {
		return domain.Transfer{}, rollback(fmt.Errorf("create transfer: %w", err))
	}

	if err := tx.Commit(); err != nil {
		return domain.Transfer{}, fmt.Errorf("commit transfer transaction: %w", err)
	}

	return transfer, nil
}

func transferFromRow(row sqlitedb.Transfer) (domain.Transfer, error) {
	timestamp, err := time.Parse(time.RFC3339Nano, row.Timestamp)
	if err != nil {
		return domain.Transfer{}, fmt.Errorf("parse transfer timestamp: %w", err)
	}

	transfer, err := domain.NewTransfer(
		row.ID,
		domain.FundID(row.FundID),
		row.Sender,
		row.Recipient,
		int(row.NumShares),
		timestamp,
	)
	if err != nil {
		return domain.Transfer{}, err
	}

	return transfer, nil
}
