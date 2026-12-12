package augment_test

import (
	"testing"
	"time"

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
	t.Parallel()
	s := InMemService()
	capTable, err := s.GetCapTable(t.Context(), "dne")
	AssertExpectedError(t, err,
		common.ErrorTypeIncorrectInput,
		"cap-table-missing-fund")
	assert.Nil(t, capTable)
}

func TestGetCapTable_NoTransactions(t *testing.T) {
	t.Parallel()
	s := InMemService()
	p := augment.FundParams{
		Name:        "Company A",
		TotalShares: 10,
	}
	fund, err := s.NewFund(t.Context(), p)
	require.NoError(t, err)

	capTable, err := s.GetCapTable(t.Context(), fund.ID)
	require.NoError(t, err)

	want := augment.CapTable{
		"Company A": augment.CapTableRow{
			Owner:         "Company A",
			Shares:        10,
			LastTimestamp: time.Time{},
		},
	}
	assert.Equal(t, want, capTable)
}

func TestGetCapTable_MultipleTransactions(t *testing.T) {
	t.Parallel()
	s := InMemService()
	fund, err := s.NewFund(t.Context(), augment.FundParams{
		Name:        "Company A",
		TotalShares: 10,
	})
	require.NoError(t, err)

	// initial cap table
	expectedCapTable := augment.CapTable{
		"Company A": augment.CapTableRow{
			Owner:         "Company A",
			Shares:        10,
			LastTimestamp: time.Time{},
		},
	}

	func() {
		t.Helper()
		capTable, err := s.GetCapTable(t.Context(), fund.ID)
		require.NoError(t, err)
		assert.Equal(t, expectedCapTable, capTable)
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
		capTable, err := s.GetCapTable(t.Context(), fund.ID)
		require.NoError(t, err)
		expectedCapTable["Company A"] = augment.CapTableRow{
			Owner:         "Company A",
			Shares:        5,
			LastTimestamp: t1.Timestamp,
		}
		expectedCapTable["alice"] = augment.CapTableRow{
			Owner:         "alice",
			Shares:        5,
			LastTimestamp: t1.Timestamp, // cheesing the comparison a little here
		}
		assert.Equal(t, expectedCapTable, capTable)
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
		capTable, err := s.GetCapTable(t.Context(), fund.ID)
		require.NoError(t, err)

		expectedCapTable["alice"] = augment.CapTableRow{
			Owner:         "alice",
			Shares:        5 - 1,
			LastTimestamp: t2.Timestamp,
		}
		expectedCapTable["bob"] = augment.CapTableRow{
			Owner:         "bob",
			Shares:        1,
			LastTimestamp: t2.Timestamp,
		}
		assert.Equal(t, expectedCapTable, capTable)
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
		capTable, err := s.GetCapTable(t.Context(), fund.ID)
		require.NoError(t, err)

		expectedCapTable["Company A"] = augment.CapTableRow{
			Owner:         "Company A",
			Shares:        5 - 1,
			LastTimestamp: t3.Timestamp,
		}
		expectedCapTable["bob"] = augment.CapTableRow{
			Owner:         "bob",
			Shares:        1 + 1,
			LastTimestamp: t3.Timestamp,
		}
		assert.Equal(t, expectedCapTable, capTable)
	}()

	txs := s.ListTransfers(t.Context(), fund.ID)
	expTxs := []augment.Transfer{t1, t2, t3}
	assert.Equal(t, expTxs, txs)
}
