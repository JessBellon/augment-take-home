package domain_test

import (
	"testing"

	"github.com/JessBellon/augment-funds/internal/common"
	"github.com/JessBellon/augment-funds/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewFund(t *testing.T) {
	t.Parallel()

	t.Run("valid fund", func(t *testing.T) {
		t.Parallel()

		id := domain.NewFundID()
		got, err := domain.NewFund(id, "Company A", 100)
		require.NoError(t, err)

		want := domain.Fund{
			ID:          id,
			Name:        "Company A",
			TotalShares: 100,
		}
		assert.Equal(t, want, got)
	})

	t.Run("boundary: minimum 1 share", func(t *testing.T) {
		t.Parallel()

		got, err := domain.NewFund(domain.NewFundID(), "Company A", 1)
		require.NoError(t, err)
		assert.Equal(t, 1, got.TotalShares)
	})

	invalidCases := []struct {
		name        string
		id          domain.FundID
		fundName    string
		totalShares int
		wantSlug    string
	}{
		{
			name:        "missing id",
			id:          domain.FundID(""),
			fundName:    "Company A",
			totalShares: 10,
			wantSlug:    "fund-missing-id",
		},
		{
			name:        "missing name",
			id:          domain.FundID("fund_1"),
			fundName:    "",
			totalShares: 10,
			wantSlug:    "fund-missing-name",
		},
		{
			name:        "zero shares",
			id:          domain.FundID("fund_1"),
			fundName:    "Company A",
			totalShares: 0,
			wantSlug:    "fund-invalid-total-shares",
		},
		{
			name:        "negative shares",
			id:          domain.FundID("fund_1"),
			fundName:    "Company A",
			totalShares: -5,
			wantSlug:    "fund-invalid-total-shares",
		},
	}

	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := domain.NewFund(tc.id, tc.fundName, tc.totalShares)
			assert.Zero(t, got)

			var slugErr common.SlugErrorer
			require.ErrorAs(t, err, &slugErr)
			assert.Equal(t, tc.wantSlug, slugErr.Slug())
			assert.Equal(t, common.ErrorTypeIncorrectInput, slugErr.ErrorType())
		})
	}
}
