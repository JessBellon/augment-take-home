// Package connect adapts the application service to the generated Connect API.
package connect

import (
	"context"
	"errors"
	"sort"

	connectrpc "connectrpc.com/connect/v2"
	fundsv1 "github.com/JessBellon/augment-funds/gen/go/augment/funds/v1"
	"github.com/JessBellon/augment-funds/gen/go/augment/funds/v1/fundsv1connect"
	"github.com/JessBellon/augment-funds/internal/app"
	"github.com/JessBellon/augment-funds/internal/common"
	"github.com/JessBellon/augment-funds/internal/domain"
	"google.golang.org/protobuf/types/known/timestamppb"
)

var _ fundsv1connect.FundServiceHandler = (*FundServiceHandler)(nil)

// FundServiceHandler is the Connect transport adapter for app.Service.
type FundServiceHandler struct {
	service *app.Service
}

// NewFundServiceHandler constructs a handler backed by service.
func NewFundServiceHandler(service *app.Service) *FundServiceHandler {
	return &FundServiceHandler{service: service}
}

// NewHandler is an alias for NewFundServiceHandler.
func NewHandler(service *app.Service) *FundServiceHandler {
	return NewFundServiceHandler(service)
}

func (h *FundServiceHandler) CreateFund(
	ctx context.Context,
	req *fundsv1.CreateFundRequest,
) (*fundsv1.CreateFundResponse, error) {
	if req == nil {
		return nil, invalidArgument("request is required")
	}
	totalShares, err := int64ToInt(req.GetTotalShares())
	if err != nil {
		return nil, err
	}
	fund, err := h.service.CreateFund(ctx, req.GetName(), totalShares)
	if err != nil {
		return nil, mapError(err)
	}

	return &fundsv1.CreateFundResponse{Fund: fundToProto(fund)}, nil
}

func (h *FundServiceHandler) GetCapTable(
	ctx context.Context,
	req *fundsv1.GetCapTableRequest,
) (*fundsv1.GetCapTableResponse, error) {
	if req == nil {
		return nil, invalidArgument("request is required")
	}
	table, err := h.service.GetCapTable(ctx, domain.FundID(req.GetFundId()))
	if err != nil {
		return nil, mapError(err)
	}
	rows := make([]*fundsv1.CapTableRow, 0, len(table))
	owners := make([]string, 0, len(table))
	for owner := range table {
		owners = append(owners, owner)
	}
	sort.Strings(owners)
	for _, owner := range owners {
		rows = append(rows, capTableRowToProto(table[owner]))
	}

	return &fundsv1.GetCapTableResponse{
		CapTable: &fundsv1.CapTable{Rows: rows},
	}, nil
}

func (h *FundServiceHandler) TransferShares(
	ctx context.Context,
	req *fundsv1.TransferSharesRequest,
) (*fundsv1.TransferSharesResponse, error) {
	if req == nil {
		return nil, invalidArgument("request is required")
	}
	numShares, err := int64ToInt(req.GetNumShares())
	if err != nil {
		return nil, err
	}
	transfer, err := h.service.TransferShares(
		ctx,
		domain.FundID(req.GetFundId()),
		req.GetFromOwner(),
		req.GetToOwner(),
		numShares,
	)
	if err != nil {
		return nil, mapError(err)
	}

	return &fundsv1.TransferSharesResponse{Transfer: transferToProto(transfer)}, nil
}

func (h *FundServiceHandler) ListTransfers(
	ctx context.Context,
	req *fundsv1.ListTransfersRequest,
) (*fundsv1.ListTransfersResponse, error) {
	if req == nil {
		return nil, invalidArgument("request is required")
	}
	transfers, err := h.service.ListTransfers(ctx, domain.FundID(req.GetFundId()))
	if err != nil {
		return nil, mapError(err)
	}
	result := make([]*fundsv1.Transfer, 0, len(transfers))
	for _, transfer := range transfers {
		result = append(result, transferToProto(transfer))
	}

	return &fundsv1.ListTransfersResponse{Transfers: result}, nil
}

func int64ToInt(value int64) (int, error) {
	maxInt := int64(^uint(0) >> 1)
	if value > maxInt || value < -maxInt-1 {
		return 0, invalidArgument("share count is outside the supported range")
	}

	return int(value), nil
}

func invalidArgument(message string) error {
	return connectrpc.NewError(connectrpc.CodeInvalidArgument, message)
}

func mapError(err error) error {
	if err == nil {
		return nil
	}
	if slugErr, ok := errors.AsType[common.SlugErrorer](err); ok {
		switch slugErr.Slug() {
		case "fund-not-found":
			return connectrpc.NewError(connectrpc.CodeNotFound, slugErr.Error())
		case "transfer-insufficient-shares":
			return connectrpc.NewError(connectrpc.CodeFailedPrecondition, slugErr.Error())
		default:
			if slugErr.ErrorType() == common.ErrorTypeIncorrectInput {
				return connectrpc.NewError(connectrpc.CodeInvalidArgument, slugErr.Error())
			}
		}
	}
	if errors.Is(err, context.Canceled) {
		return connectrpc.NewError(connectrpc.CodeCanceled, err.Error())
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return connectrpc.NewError(connectrpc.CodeDeadlineExceeded, err.Error())
	}

	return connectrpc.NewError(connectrpc.CodeInternal, err.Error())
}

func fundToProto(fund domain.Fund) *fundsv1.Fund {
	return &fundsv1.Fund{
		Id:          string(fund.ID),
		Name:        fund.Name,
		TotalShares: int64(fund.TotalShares),
	}
}

func transferToProto(transfer domain.Transfer) *fundsv1.Transfer {
	return &fundsv1.Transfer{
		Id:        transfer.ID,
		FundId:    string(transfer.FundID),
		FromOwner: transfer.From,
		ToOwner:   transfer.To,
		NumShares: int64(transfer.NumShares),
		Timestamp: timestamppb.New(transfer.Timestamp),
	}
}

func capTableRowToProto(row domain.CapTableRow) *fundsv1.CapTableRow {
	result := &fundsv1.CapTableRow{
		Owner:  row.Owner,
		Shares: int64(row.Shares),
	}
	if !row.LastTimestamp.IsZero() {
		result.LastTimestamp = timestamppb.New(row.LastTimestamp)
	}

	return result
}
