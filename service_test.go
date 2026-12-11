package augment_test

import (
	"testing"

	augment "github.com/JessBellon/augment-funds"
	"github.com/JessBellon/augment-funds/common"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func InMemService() augment.Service {
	return augment.Service{
		FS: augment.NewFundStore(),
		TS: augment.NewTransferStore(),
	}
}

func AssertExpectedError(t *testing.T, err error, typ common.ErrorType, slug string) {
	t.Helper()
	var slugErr common.SlugErrorer
	require.ErrorAs(t, err, &slugErr)
	assert.Equal(t, slug, slugErr.Slug())
	assert.Equal(t, typ, slugErr.ErrorType())
}

func TestGetCapTable_FundDoesNotExist(t *testing.T) {
	s := InMemService()
	cap, err := s.GetCapTable(t.Context(), "dne")
	AssertExpectedError(t, err,
		common.ErrorTypeIncorrectInput,
		"cap-table-missing-fund")
	assert.Nil(t, cap)
}

func TestGetCapTable_NoTransactions(t *testing.T) {
	s := InMemService()
	fund, err := s.NewFund(t.Context(), augment.FundParams{
		Name:        "Company A",
		TotalShares: 10,
	})
	require.NoError(t, err)

	cap, err := s.GetCapTable(t.Context(), fund.ID)
	require.NoError(t, err)

	exp := map[string]int{"Company A": 10}
	assert.Equal(t, exp, cap)
}

func TestGetCapTable_MultipleTransactions(t *testing.T) {
	s := InMemService()
	fund, err := s.NewFund(t.Context(), augment.FundParams{
		Name:        "Company A",
		TotalShares: 10,
	})
	require.NoError(t, err)
	// initial cap table
	func() {
		t.Helper()
		cap, err := s.GetCapTable(t.Context(), fund.ID)
		require.NoError(t, err)
		exp := map[string]int{"Company A": 10}
		assert.Equal(t, exp, cap)
	}()

	// transfer 1
	t1, err := s.CreateTransfer(t.Context(), augment.TransferParams{
		From:      fund.Name,
		To:        "alice",
		NumShares: 5,
		FundID:    fund.ID,
	})
	require.NoError(t, err)
	func() {
		t.Helper()
		cap, err := s.GetCapTable(t.Context(), fund.ID)
		require.NoError(t, err)
		exp := map[string]int{"Company A": 5, "alice": 5}
		assert.Equal(t, exp, cap)
	}()

	// transfer 2
	t2, err := s.CreateTransfer(t.Context(), augment.TransferParams{
		From:      "alice",
		To:        "bob",
		NumShares: 1,
		FundID:    fund.ID,
	})
	require.NoError(t, err)
	func() {
		t.Helper()
		cap, err := s.GetCapTable(t.Context(), fund.ID)
		require.NoError(t, err)
		exp := map[string]int{"Company A": 5, "alice": 4, "bob": 1}
		assert.Equal(t, exp, cap)
	}()
	// transfer 3
	t3, err := s.CreateTransfer(t.Context(), augment.TransferParams{
		From:      fund.Name,
		To:        "bob",
		NumShares: 1,
		FundID:    fund.ID,
	})
	require.NoError(t, err)

	func() {
		t.Helper()
		cap, err := s.GetCapTable(t.Context(), fund.ID)
		require.NoError(t, err)
		exp := map[string]int{"Company A": 4, "alice": 4, "bob": 2}
		assert.Equal(t, exp, cap)
	}()

	txs := s.ListTransfers(t.Context(), fund.ID)
	expTxs := []augment.Transfer{t1, t2, t3}
	assert.Equal(t, expTxs, txs)
}
