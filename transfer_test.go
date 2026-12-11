package augment_test

import (
	"testing"

	"github.com/JessBellon/augment-funds"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewTransfer_FundDoesNotExist(t *testing.T) {
	s := InMemService()
	_, err := s.CreateTransfer(t.Context(), augment.TransferParams{
		From:      "Company DNE",
		To:        "Somebody",
		NumShares: 10,
		FundID:    "DNE",
	})
	require.ErrorIs(t, err, augment.ErrPrecondition)
	require.ErrorIs(t, err, augment.ErrMissingFund)
}
func TestNewTransfer_NotEnoughShares(t *testing.T) {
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
	require.ErrorIs(t, err, augment.ErrPrecondition)
	require.ErrorIs(t, err, augment.ErrNotEnoughSharesToTransfer)
}

func TestNewTransfer_ErrValidation(t *testing.T) {
	s := InMemService()
	_, err := s.NewFund(t.Context(), augment.FundParams{
		Name:        "Company A",
		TotalShares: 1000,
	})
	require.NoError(t, err)

	tests := map[string]struct {
		input   augment.TransferParams
		want    augment.Transfer
		wantErr error
	}{
		"missing from": {
			input:   augment.TransferParams{},
			wantErr: augment.ErrInvalidArgument,
		},
		"missing to": {
			input:   augment.TransferParams{From: "alice"},
			wantErr: augment.ErrInvalidArgument,
		},
		"from == to": {
			input: augment.TransferParams{
				From: "alice", To: "alice",
			},
			wantErr: augment.ErrInvalidArgument,
		},
		"0 shares": {
			input: augment.TransferParams{
				From: "alice", To: "bob",
			},
			wantErr: augment.ErrInvalidArgument,
		},
		"negative shares": {
			input: augment.TransferParams{

				From: "alice", To: "bob",
				NumShares: -1,
			},
			wantErr: augment.ErrInvalidArgument,
		},
		"missing fundID": {
			input: augment.TransferParams{
				From: "alice", To: "bob",
				NumShares: 10,
			},
			wantErr: augment.ErrInvalidArgument,
		},
		"valid": {
			input: augment.TransferParams{
				From:      "Company A",
				To:        "bob",
				NumShares: 100,
				FundID:    "fund_1",
			},
			want: augment.Transfer{
				ID:        "transfer_1",
				From:      "Company A",
				To:        "bob",
				NumShares: 100,
				FundID:    "fund_1",
			},
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got, err := s.CreateTransfer(t.Context(), test.input)
			assert.ErrorIs(t, err, test.wantErr)

			test.want.Timestamp = got.Timestamp
			assert.Equal(t, test.want, got)
		})
	}

}
