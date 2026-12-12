package domain_test

import (
	"testing"
	"time"

	"github.com/JessBellon/augment-funds/internal/common"
	"github.com/JessBellon/augment-funds/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewCapTableFromTransfers(t *testing.T) {
	t.Parallel()

	t1 := time.Date(2026, 1, 10, 12, 0, 0, 0, time.UTC)
	t2 := time.Date(2026, 1, 11, 12, 0, 0, 0, time.UTC)

	t.Run("no transfers initializes fund with all shares", func(t *testing.T) {
		t.Parallel()

		fund, err := domain.NewFund("fund_1", "Company A", 1000)
		require.NoError(t, err)

		got, err := domain.NewCapTableFromTransfers(fund, nil)
		require.NoError(t, err)

		want := domain.CapTable{
			"Company A": {
				Owner:         "Company A",
				Shares:        1000,
				LastTimestamp: time.Time{},
			},
		}
		assert.Equal(t, want, got)
	})

	t.Run("multi-hop transfers update balances and timestamps", func(t *testing.T) {
		t.Parallel()

		fund, err := domain.NewFund("fund_1", "Company A", 1000)
		require.NoError(t, err)

		transfers := []domain.Transfer{
			{
				ID:        "transfer_1",
				FundID:    "fund_1",
				From:      "Company A",
				To:        "Alice",
				NumShares: 400,
				Timestamp: t1,
			},
			{
				ID:        "transfer_2",
				FundID:    "fund_1",
				From:      "Alice",
				To:        "Bob",
				NumShares: 150,
				Timestamp: t2,
			},
		}

		got, err := domain.NewCapTableFromTransfers(fund, transfers)
		require.NoError(t, err)

		want := domain.CapTable{
			"Company A": {
				Owner:         "Company A",
				Shares:        600,
				LastTimestamp: t1,
			},
			"Alice": {
				Owner:         "Alice",
				Shares:        250,
				LastTimestamp: t2,
			},
			"Bob": {
				Owner:         "Bob",
				Shares:        150,
				LastTimestamp: t2,
			},
		}
		assert.Equal(t, want, got)
	})

	t.Run("exact balance transfer leaves sender with zero shares", func(t *testing.T) {
		t.Parallel()

		fund, err := domain.NewFund("fund_1", "Company A", 100)
		require.NoError(t, err)

		transfers := []domain.Transfer{
			{
				ID:        "transfer_1",
				FundID:    "fund_1",
				From:      "Company A",
				To:        "Alice",
				NumShares: 100,
				Timestamp: t1,
			},
		}

		got, err := domain.NewCapTableFromTransfers(fund, transfers)
		require.NoError(t, err)
		assert.Equal(t, 0, got["Company A"].Shares)
		assert.Equal(t, 100, got["Alice"].Shares)
	})

	errorCases := []struct {
		name      string
		transfers []domain.Transfer
		wantSlug  string
	}{
		{
			name: "sender not in cap table",
			transfers: []domain.Transfer{
				{
					ID:        "transfer_1",
					FundID:    "fund_1",
					From:      "Unknown Investor",
					To:        "Alice",
					NumShares: 10,
					Timestamp: t1,
				},
			},
			wantSlug: "transfer-insufficient-shares",
		},
		{
			name: "sender exceeds initial pool",
			transfers: []domain.Transfer{
				{
					ID:        "transfer_1",
					FundID:    "fund_1",
					From:      "Company A",
					To:        "Alice",
					NumShares: 101,
					Timestamp: t1,
				},
			},
			wantSlug: "transfer-insufficient-shares",
		},
		{
			name: "second hop exceeds recipient balance",
			transfers: []domain.Transfer{
				{
					ID:        "transfer_1",
					FundID:    "fund_1",
					From:      "Company A",
					To:        "Alice",
					NumShares: 50,
					Timestamp: t1,
				},
				{
					ID:        "transfer_2",
					FundID:    "fund_1",
					From:      "Alice",
					To:        "Bob",
					NumShares: 51,
					Timestamp: t2,
				},
			},
			wantSlug: "transfer-insufficient-shares",
		},
	}

	for _, tc := range errorCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			fund, err := domain.NewFund("fund_1", "Company A", 100)
			require.NoError(t, err)

			got, err := domain.NewCapTableFromTransfers(fund, tc.transfers)
			assert.Nil(t, got)

			var slugErr common.SlugErrorer
			require.ErrorAs(t, err, &slugErr)
			assert.Equal(t, tc.wantSlug, slugErr.Slug())
			assert.Equal(t, common.ErrorTypeIncorrectInput, slugErr.ErrorType())
		})
	}
}

func TestCapTable_CanTransfer(t *testing.T) {
	t.Parallel()

	ct := domain.CapTable{
		"Alice": {Owner: "Alice", Shares: 50},
	}

	cases := []struct {
		name   string
		owner  string
		shares int
		want   bool
	}{
		{name: "valid partial transfer", owner: "Alice", shares: 25, want: true},
		{
			name:   "boundary: one share",
			owner:  "Alice",
			shares: 1,
			want:   true,
		}, // Mutation test finding
		{name: "boundary: exact balance", owner: "Alice", shares: 50, want: true},
		{name: "boundary: one over balance", owner: "Alice", shares: 51, want: false},
		{name: "boundary: zero shares", owner: "Alice", shares: 0, want: false},
		{name: "negative shares", owner: "Alice", shares: -10, want: false},
		{name: "unknown owner", owner: "Bob", shares: 1, want: false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tc.want, ct.CanTransfer(tc.owner, tc.shares))
		})
	}
}

func TestCapTableRow_CanTake(t *testing.T) {
	t.Parallel()

	r := domain.CapTableRow{Shares: 10}

	assert.True(t, r.CanTake(1))
	assert.True(t, r.CanTake(10))
	assert.False(t, r.CanTake(11))
}
