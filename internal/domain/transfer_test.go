package domain_test

import (
	"testing"
	"time"

	"github.com/JessBellon/augment-funds/internal/common"
	"github.com/JessBellon/augment-funds/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewTransfer(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 1, 10, 12, 0, 0, 0, time.UTC)

	t.Run("valid transfer", func(t *testing.T) {
		t.Parallel()
		fid := domain.FundID("fund_1")
		got, err := domain.NewTransfer("transfer_1", fid, "Company A", "Alice", 50, now)
		require.NoError(t, err)

		want := domain.Transfer{
			ID:        "transfer_1",
			FundID:    fid,
			From:      "Company A",
			To:        "Alice",
			NumShares: 50,
			Timestamp: now,
		}
		assert.Equal(t, want, got)
	})

	t.Run("boundary: minimum 1 share", func(t *testing.T) {
		t.Parallel()

		got, err := domain.NewTransfer(
			"transfer_1",
			domain.FundID("fund_1"),
			"Company A",
			"Alice",
			1,
			now,
		)
		require.NoError(t, err)
		assert.Equal(t, 1, got.NumShares)
	})

	invalidCases := []struct {
		name      string
		id        string
		fundID    domain.FundID
		from      string
		to        string
		numShares int
		timestamp time.Time
		wantSlug  string
	}{
		{
			name:      "missing id",
			id:        "",
			fundID:    domain.FundID("fund_1"),
			from:      "Company A",
			to:        "Alice",
			numShares: 10,
			timestamp: now,
			wantSlug:  "transfer-missing-id",
		},
		{
			name:      "missing fund id",
			id:        "transfer_1",
			fundID:    domain.FundID(""),
			from:      "Company A",
			to:        "Alice",
			numShares: 10,
			timestamp: now,
			wantSlug:  "transfer-missing-fund-id",
		},
		{
			name:      "missing sender",
			id:        "transfer_1",
			fundID:    domain.FundID("fund_1"),
			from:      "",
			to:        "Alice",
			numShares: 10,
			timestamp: now,
			wantSlug:  "transfer-missing-from",
		},
		{
			name:      "missing recipient",
			id:        "transfer_1",
			fundID:    domain.FundID("fund_1"),
			from:      "Company A",
			to:        "",
			numShares: 10,
			timestamp: now,
			wantSlug:  "transfer-missing-to",
		},
		{
			name:      "same sender and recipient",
			id:        "transfer_1",
			fundID:    domain.FundID("fund_1"),
			from:      "Alice",
			to:        "Alice",
			numShares: 10,
			timestamp: now,
			wantSlug:  "transfer-same-owner",
		},
		{
			name:      "zero shares",
			id:        "transfer_1",
			fundID:    domain.FundID("fund_1"),
			from:      "Company A",
			to:        "Alice",
			numShares: 0,
			timestamp: now,
			wantSlug:  "transfer-invalid-shares",
		},
		{
			name:      "negative shares",
			id:        "transfer_1",
			fundID:    domain.FundID("fund_1"),
			from:      "Company A",
			to:        "Alice",
			numShares: -1,
			timestamp: now,
			wantSlug:  "transfer-invalid-shares",
		},
		{
			name:      "zero timestamp",
			id:        "transfer_1",
			fundID:    domain.FundID("fund_1"),
			from:      "Company A",
			to:        "Alice",
			numShares: 10,
			timestamp: time.Time{},
			wantSlug:  "transfer-missing-timestamp",
		},
	}

	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := domain.NewTransfer(
				tc.id,
				tc.fundID,
				tc.from,
				tc.to,
				tc.numShares,
				tc.timestamp,
			)
			assert.Zero(t, got)

			var slugErr common.SlugErrorer
			require.ErrorAs(t, err, &slugErr)
			assert.Equal(t, tc.wantSlug, slugErr.Slug())
			assert.Equal(t, common.ErrorTypeIncorrectInput, slugErr.ErrorType())
		})
	}
}
