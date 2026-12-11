package augment_test

import (
	"testing"

	augment "github.com/JessBellon/augment-funds"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewFund(t *testing.T) {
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
	s := InMemService()
	got, err := s.NewFund(t.Context(), augment.FundParams{
		Name:        "",
		TotalShares: 10,
	})
	require.ErrorIs(t, err, augment.ErrInvalidArgument)

	want := augment.Fund{}
	assert.Equal(t, want, got)
}

func TestNewFund_ErrMissingTotalShares(t *testing.T) {
	s := InMemService()
	got, err := s.NewFund(t.Context(), augment.FundParams{
		Name:        "Company A",
		TotalShares: 0,
	})
	require.ErrorIs(t, err, augment.ErrInvalidArgument)
	want := augment.Fund{}
	assert.Equal(t, want, got)
}
