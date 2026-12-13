package app_test

import (
	"sync"
	"sync/atomic"
	"testing"

	"github.com/JessBellon/augment-funds/internal/app"
	"github.com/JessBellon/augment-funds/internal/common"
	"github.com/JessBellon/augment-funds/internal/domain"
	"github.com/JessBellon/augment-funds/internal/storage/memory"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestService() *app.Service {
	return app.NewService(
		memory.NewFundStore(),
		memory.NewTransferStore(),
	)
}

func TestService_CreateFund(t *testing.T) {
	t.Parallel()

	t.Run("creates and persists valid fund", func(t *testing.T) {
		t.Parallel()

		svc := newTestService()

		got, err := svc.CreateFund(t.Context(), "Company A", 1000)
		require.NoError(t, err)

		want := domain.Fund{
			ID:          got.ID,
			Name:        "Company A",
			TotalShares: 1000,
		}
		assert.Equal(t, want, got)
	})

	t.Run("propagates domain validation error", func(t *testing.T) {
		t.Parallel()

		svc := newTestService()

		_, err := svc.CreateFund(t.Context(), "", 1000)

		var slugErr common.SlugErrorer
		require.ErrorAs(t, err, &slugErr)
		assert.Equal(t, "fund-missing-name", slugErr.Slug())
		assert.Equal(t, common.ErrorTypeIncorrectInput, slugErr.ErrorType())
	})
}

func TestService_TransferSharesAndGetCapTable(t *testing.T) {
	t.Parallel()

	t.Run("executes multi-hop transfers and updates cap table", func(t *testing.T) {
		t.Parallel()

		svc := newTestService()

		fund, err := svc.CreateFund(t.Context(), "Company A", 1000)
		require.NoError(t, err)

		tr1, err := svc.TransferShares(t.Context(), fund.ID, "Company A", "Alice", 400)
		require.NoError(t, err)
		assert.False(t, tr1.Timestamp.IsZero())

		_, err = svc.TransferShares(t.Context(), fund.ID, "Alice", "Bob", 150)
		require.NoError(t, err)

		ct, err := svc.GetCapTable(t.Context(), fund.ID)
		require.NoError(t, err)

		assert.Equal(t, 600, ct["Company A"].Shares)
		assert.Equal(t, 250, ct["Alice"].Shares)
		assert.Equal(t, 150, ct["Bob"].Shares)
	})

	t.Run("returns not found error for unknown fund", func(t *testing.T) {
		t.Parallel()

		svc := newTestService()

		_, err := svc.TransferShares(t.Context(), "fund_999", "Company A", "Alice", 10)

		var slugErr common.SlugErrorer
		require.ErrorAs(t, err, &slugErr)
		assert.Equal(t, "fund-not-found", slugErr.Slug())
	})

	t.Run("rejects transfer when sender lacks sufficient shares", func(t *testing.T) {
		t.Parallel()

		svc := newTestService()

		fund, err := svc.CreateFund(t.Context(), "Company A", 100)
		require.NoError(t, err)

		_, err = svc.TransferShares(t.Context(), fund.ID, "Company A", "Alice", 101)

		var slugErr common.SlugErrorer
		require.ErrorAs(t, err, &slugErr)
		assert.Equal(t, "transfer-insufficient-shares", slugErr.Slug())
		assert.Equal(t, common.ErrorTypeIncorrectInput, slugErr.ErrorType())
	})

	t.Run("prevents overdraft under concurrent transfers", func(t *testing.T) {
		t.Parallel()

		svc := newTestService()

		fund, err := svc.CreateFund(t.Context(), "Company A", 100)
		require.NoError(t, err)

		const workers = 20
		var (
			wg        sync.WaitGroup
			succeeded atomic.Int32
		)
		wg.Add(workers)

		for range workers {
			go func() {
				defer wg.Done()
				_, err := svc.TransferShares(t.Context(), fund.ID, "Company A", "Alice", 10)
				if err == nil {
					succeeded.Add(1)
				}
			}()
		}

		wg.Wait()

		assert.Equal(t, int32(10), succeeded.Load())

		ct, err := svc.GetCapTable(t.Context(), fund.ID)
		require.NoError(t, err)
		assert.Equal(t, 0, ct["Company A"].Shares)
		assert.Equal(t, 100, ct["Alice"].Shares)
	})
}

func TestService_ListTransfers(t *testing.T) {
	t.Parallel()

	t.Run("returns transfers in recording order", func(t *testing.T) {
		t.Parallel()

		svc := newTestService()
		fund, err := svc.CreateFund(t.Context(), "Company A", 1000)
		require.NoError(t, err)

		first, err := svc.TransferShares(t.Context(), fund.ID, fund.Name, "Alice", 400)
		require.NoError(t, err)
		second, err := svc.TransferShares(t.Context(), fund.ID, "Alice", "Bob", 150)
		require.NoError(t, err)

		got, err := svc.ListTransfers(t.Context(), fund.ID)
		require.NoError(t, err)
		assert.Equal(t, []domain.Transfer{first, second}, got)
	})

	t.Run("returns an empty history for a fund without transfers", func(t *testing.T) {
		t.Parallel()

		svc := newTestService()
		fund, err := svc.CreateFund(t.Context(), "Company A", 1000)
		require.NoError(t, err)

		got, err := svc.ListTransfers(t.Context(), fund.ID)
		require.NoError(t, err)
		assert.Empty(t, got)
	})

	t.Run("returns not found error for unknown fund", func(t *testing.T) {
		t.Parallel()

		svc := newTestService()

		_, err := svc.ListTransfers(t.Context(), "fund_999")

		var slugErr common.SlugErrorer
		require.ErrorAs(t, err, &slugErr)
		assert.Equal(t, "fund-not-found", slugErr.Slug())
	})
}
