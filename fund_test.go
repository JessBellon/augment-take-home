package augment_test

import (
	"testing"

	augment "github.com/JessBellon/augment-funds"
	"github.com/JessBellon/augment-funds/common"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewFund(t *testing.T) {
	t.Parallel()
	s := InMemService()
	got, err := s.NewFund(t.Context(),
		augment.FundParams{
			Name:        "Company A",
			TotalShares: 10,
		})
	require.NoError(t, err)

	want := augment.Fund{
		ID:          "fund_1",
		Name:        "Company A",
		TotalShares: 10,
	}
	assert.Equal(t, want, got)
}

func TestNewFund_ErrMissingName(t *testing.T) {
	t.Parallel()
	s := InMemService()
	_, err := s.NewFund(t.Context(), augment.FundParams{
		Name:        "",
		TotalShares: 10,
	})

	var slugErr common.SlugErrorer
	require.ErrorAs(t, err, &slugErr)
	assert.Equal(t, "fund-missing-name", slugErr.Slug())
	assert.Equal(t, common.ErrorTypeIncorrectInput, slugErr.ErrorType())
}

func TestNewFund_ErrMissingTotalShares(t *testing.T) {
	t.Parallel()
	s := InMemService()
	_, err := s.NewFund(t.Context(), augment.FundParams{
		Name:        "Company A",
		TotalShares: 0,
	})

	var slugErr common.SlugErrorer
	require.ErrorAs(t, err, &slugErr)
	assert.Equal(t, "fund-invalid-total-shares", slugErr.Slug())
	assert.Equal(t, common.ErrorTypeIncorrectInput, slugErr.ErrorType())
}
