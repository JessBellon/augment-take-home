package augment_test

import (
	"testing"

	"github.com/JessBellon/augment-funds"
	"github.com/JessBellon/augment-funds/common"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewTransfer_FundDoesNotExist(t *testing.T) {
	t.Parallel()
	s := InMemService()
	_, err := s.CreateTransfer(t.Context(), augment.TransferParams{
		From:      "Company DNE",
		To:        "Somebody",
		NumShares: 10,
		FundID:    "DNE",
	})
	AssertExpectedError(t, err,
		common.ErrorTypeIncorrectInput,
		"cap-table-missing-fund")
}

func TestNewTransfer_NotEnoughShares(t *testing.T) {
	t.Parallel()
	s := InMemService()
	fund, err := s.NewFund(t.Context(), augment.FundParams{
		Name:        "Company A",
		TotalShares: 1,
	})
	require.NoError(t, err)
	_, err = s.CreateTransfer(t.Context(), augment.TransferParams{
		From:      fund.Name,
		To:        "alice",
		NumShares: 10,
		FundID:    fund.ID,
	})
	AssertExpectedError(t, err,
		common.ErrorTypeUnknown,
		"too-few-shares")
}

func TestNewTransfer_ErrValidation(t *testing.T) {
	t.Parallel()
	s := InMemService()
	_, err := s.NewFund(t.Context(), augment.FundParams{
		Name:        "Company A",
		TotalShares: 1000,
	})
	require.NoError(t, err)

	tests := map[string]struct {
		input       augment.TransferParams
		wantSlug    string
		wantErrType common.ErrorType
	}{
		"missing from": {
			input:       augment.TransferParams{},
			wantSlug:    "transfer-missing-from",
			wantErrType: common.ErrorTypeIncorrectInput,
		},
		"missing to": {
			input:       augment.TransferParams{From: "alice"},
			wantSlug:    "transfer-missing-to",
			wantErrType: common.ErrorTypeIncorrectInput,
		},
		"from == to": {
			input: augment.TransferParams{
				From: "alice",
				To:   "alice",
			},
			wantSlug:    "invalid-transfer",
			wantErrType: common.ErrorTypeIncorrectInput,
		},
		"0 shares": {
			input: augment.TransferParams{
				From: "alice",
				To:   "bob",
			},
			wantSlug:    "invalid-shares",
			wantErrType: common.ErrorTypeIncorrectInput,
		},
		"negative shares": {
			input: augment.TransferParams{
				From:      "alice",
				To:        "bob",
				NumShares: -1,
			},
			wantSlug:    "invalid-shares",
			wantErrType: common.ErrorTypeIncorrectInput,
		},
		"missing fundID": {
			input: augment.TransferParams{
				From:      "alice",
				To:        "bob",
				NumShares: 10,
			},
			wantSlug:    "transfer-missing-fund-id",
			wantErrType: common.ErrorTypeIncorrectInput,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			_, err := s.CreateTransfer(t.Context(), test.input)
			AssertExpectedError(t, err, test.wantErrType, test.wantSlug)
		})
	}
}

// Mutation test finding (INCREMENT_DECREMENT).
func TestTransferStore_NextID(t *testing.T) {
	t.Parallel()
	s := augment.NewTransferStore()
	id := s.NextID()
	assert.Equal(t, "transfer_1", id)
}
