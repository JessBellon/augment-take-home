package connect_test

import (
	"context"
	"math"
	"strconv"
	"testing"

	connectrpc "connectrpc.com/connect/v2"
	fundsv1 "github.com/JessBellon/augment-funds/gen/go/augment/funds/v1"
	"github.com/JessBellon/augment-funds/internal/app"
	"github.com/JessBellon/augment-funds/internal/storage/memory"
	transport "github.com/JessBellon/augment-funds/internal/transport/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newHandler() *transport.FundServiceHandler {
	return transport.NewFundServiceHandler(app.NewService(
		memory.NewFundStore(),
		memory.NewTransferStore(),
	))
}

func TestFundServiceHandlerSuccessAndConversions(t *testing.T) {
	t.Parallel()

	h := newHandler()
	created, err := h.CreateFund(context.Background(), &fundsv1.CreateFundRequest{
		Name:        "Augment",
		TotalShares: 100,
	})
	require.NoError(t, err)
	require.NotNil(t, created.GetFund())
	assert.Equal(t, int64(100), created.GetFund().GetTotalShares())

	initial, err := h.GetCapTable(
		context.Background(),
		&fundsv1.GetCapTableRequest{FundId: created.GetFund().GetId()},
	)
	require.NoError(t, err)
	require.Len(t, initial.GetCapTable().GetRows(), 1)
	assert.Nil(t, initial.GetCapTable().GetRows()[0].GetLastTimestamp())

	transfer, err := h.TransferShares(context.Background(), &fundsv1.TransferSharesRequest{
		FundId: created.GetFund().GetId(), FromOwner: "Augment", ToOwner: "Zed", NumShares: 25,
	})
	require.NoError(t, err)
	assert.Equal(t, int64(25), transfer.GetTransfer().GetNumShares())
	require.NotNil(t, transfer.GetTransfer().GetTimestamp())

	table, err := h.GetCapTable(
		context.Background(),
		&fundsv1.GetCapTableRequest{FundId: created.GetFund().GetId()},
	)
	require.NoError(t, err)
	require.Len(t, table.GetCapTable().GetRows(), 2)
	assert.Equal(t, "Augment", table.GetCapTable().GetRows()[0].GetOwner())
	assert.Equal(t, "Zed", table.GetCapTable().GetRows()[1].GetOwner())
	assert.NotNil(t, table.GetCapTable().GetRows()[1].GetLastTimestamp())

	history, err := h.ListTransfers(
		context.Background(),
		&fundsv1.ListTransfersRequest{FundId: created.GetFund().GetId()},
	)
	require.NoError(t, err)
	require.Len(t, history.GetTransfers(), 1)
	assert.Equal(t, transfer.GetTransfer().GetId(), history.GetTransfers()[0].GetId())
}

func TestFundServiceHandlerErrorMappings(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		call func(*transport.FundServiceHandler) error
		code connectrpc.Code
	}{
		{
			name: "validation",
			call: func(h *transport.FundServiceHandler) error {
				_, err := h.CreateFund(
					context.Background(),
					&fundsv1.CreateFundRequest{TotalShares: 1},
				)

				return err
			},
			code: connectrpc.CodeInvalidArgument,
		},
		{
			name: "not found",
			call: func(h *transport.FundServiceHandler) error {
				_, err := h.GetCapTable(
					context.Background(),
					&fundsv1.GetCapTableRequest{FundId: "missing"},
				)

				return err
			},
			code: connectrpc.CodeNotFound,
		},
		{
			name: "insufficient balance",
			call: func(h *transport.FundServiceHandler) error {
				fund, err := h.CreateFund(
					context.Background(),
					&fundsv1.CreateFundRequest{Name: "Fund", TotalShares: 10},
				)
				require.NoError(t, err)
				_, err = h.TransferShares(context.Background(), &fundsv1.TransferSharesRequest{
					FundId: fund.GetFund().
						GetId(),
					FromOwner: "Fund",
					ToOwner:   "Buyer",
					NumShares: 11,
				})

				return err
			},
			code: connectrpc.CodeFailedPrecondition,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.code, connectrpc.CodeOf(tt.call(newHandler())))
		})
	}
}

func TestFundServiceHandlerRejectsIntOverflow(t *testing.T) {
	t.Parallel()

	if strconv.IntSize == 64 {
		t.Skip("int64 is the native int range")
	}

	_, err := newHandler().CreateFund(context.Background(), &fundsv1.CreateFundRequest{
		Name: "Fund", TotalShares: math.MaxInt64,
	})
	assert.Equal(t, connectrpc.CodeInvalidArgument, connectrpc.CodeOf(err))
}
