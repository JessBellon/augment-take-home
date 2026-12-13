package app

import (
	"context"
	"time"

	"github.com/JessBellon/augment-funds/internal/common"
	"github.com/JessBellon/augment-funds/internal/domain"
)

// Service orchestrates fund, transfer, and cap table use cases.
type Service struct {
	funds     domain.FundRepository
	transfers domain.TransferRepository
}

// NewService constructs a Service with its required domain repositories.
func NewService(funds domain.FundRepository, transfers domain.TransferRepository) *Service {
	return &Service{
		funds:     funds,
		transfers: transfers,
	}
}

// CreateFund generates a new fund ID, validates domain invariants, and persists the fund.
func (s *Service) CreateFund(
	ctx context.Context,
	name string,
	totalShares int,
) (domain.Fund, error) {
	id := domain.NewFundID()

	fund, err := domain.NewFund(id, name, totalShares)
	if err != nil {
		return domain.Fund{}, err
	}

	if err := s.funds.Save(ctx, fund); err != nil {
		return domain.Fund{}, err
	}

	return fund, nil
}

// TransferShares atomically validates share availability and records a new transfer.
func (s *Service) TransferShares(
	ctx context.Context,
	fundID domain.FundID,
	from string,
	to string,
	numShares int,
) (domain.Transfer, error) {
	fund, err := s.funds.Get(ctx, fundID)
	if err != nil {
		return domain.Transfer{}, err
	}

	// Allocate ID before acquiring the repository lock inside RecordTransfer.
	id := domain.NewTransferID()

	return s.transfers.RecordTransfer(
		ctx,
		fundID,
		func(existing []domain.Transfer) (domain.Transfer, error) {
			capTable, err := domain.NewCapTableFromTransfers(fund, existing)
			if err != nil {
				return domain.Transfer{}, err
			}

			if !capTable.CanTransfer(from, numShares) {
				return domain.Transfer{}, common.NewIncorrectInputError(
					"insufficient shares for transfer",
					"transfer-insufficient-shares",
				)
			}

			return domain.NewTransfer(id, fundID, from, to, numShares, time.Now().UTC())
		},
	)
}

// GetCapTable loads a fund and its transfer history to compute the current cap table.
func (s *Service) GetCapTable(ctx context.Context, fundID domain.FundID) (domain.CapTable, error) {
	fund, err := s.funds.Get(ctx, fundID)
	if err != nil {
		return nil, err
	}

	transfers, err := s.transfers.ListByFundID(ctx, fundID)
	if err != nil {
		return nil, err
	}

	return domain.NewCapTableFromTransfers(fund, transfers)
}

// ListTransfers returns a fund's transfer history in the order transfers were recorded.
func (s *Service) ListTransfers(
	ctx context.Context,
	fundID domain.FundID,
) ([]domain.Transfer, error) {
	if _, err := s.funds.Get(ctx, fundID); err != nil {
		return nil, err
	}

	return s.transfers.ListByFundID(ctx, fundID)
}
