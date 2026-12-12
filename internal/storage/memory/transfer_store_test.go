package memory_test

import (
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/JessBellon/augment-funds/internal/common"
	"github.com/JessBellon/augment-funds/internal/domain"
	"github.com/JessBellon/augment-funds/internal/storage/memory"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTransferStore_NextID(t *testing.T) {
	t.Parallel()

	store := memory.NewTransferStore()

	id1, err := store.NextID(t.Context())
	require.NoError(t, err)
	assert.Equal(t, "transfer_1", id1)

	id2, err := store.NextID(t.Context())
	require.NoError(t, err)
	assert.Equal(t, "transfer_2", id2)
}

func TestTransferStore_RecordAndListByFundID(t *testing.T) {
	t.Parallel()

	t1 := time.Date(2026, 1, 10, 12, 0, 0, 0, time.UTC)
	t2 := time.Date(2026, 1, 11, 12, 0, 0, 0, time.UTC)

	t.Run("returns empty slice for fund with no transfers", func(t *testing.T) {
		t.Parallel()

		store := memory.NewTransferStore()
		got, err := store.ListByFundID(t.Context(), "fund_1")
		require.NoError(t, err)
		assert.Empty(t, got)
	})

	t.Run("records transfers in order and isolates by fund ID", func(t *testing.T) {
		t.Parallel()

		store := memory.NewTransferStore()

		tr1, err := domain.NewTransfer("transfer_1", "fund_1", "Company A", "Alice", 100, t1)
		require.NoError(t, err)

		tr2, err := domain.NewTransfer("transfer_2", "fund_1", "Alice", "Bob", 40, t2)
		require.NoError(t, err)

		otherFundTr, err := domain.NewTransfer(
			"transfer_3",
			"fund_2",
			"Company B",
			"Charlie",
			50,
			t1,
		)
		require.NoError(t, err)

		_, err = store.RecordTransfer(
			t.Context(),
			"fund_1",
			func(existing []domain.Transfer) (domain.Transfer, error) {
				assert.Empty(t, existing)

				return tr1, nil
			},
		)
		require.NoError(t, err)

		_, err = store.RecordTransfer(
			t.Context(),
			"fund_1",
			func(existing []domain.Transfer) (domain.Transfer, error) {
				assert.Equal(t, []domain.Transfer{tr1}, existing)

				return tr2, nil
			},
		)
		require.NoError(t, err)

		_, err = store.RecordTransfer(
			t.Context(),
			"fund_2",
			func(_ []domain.Transfer) (domain.Transfer, error) {
				return otherFundTr, nil
			},
		)
		require.NoError(t, err)

		gotFund1, err := store.ListByFundID(t.Context(), "fund_1")
		require.NoError(t, err)
		assert.Equal(t, []domain.Transfer{tr1, tr2}, gotFund1)

		gotFund2, err := store.ListByFundID(t.Context(), "fund_2")
		require.NoError(t, err)
		assert.Equal(t, []domain.Transfer{otherFundTr}, gotFund2)
	})

	t.Run("does not persist transfer when callback returns error", func(t *testing.T) {
		t.Parallel()

		store := memory.NewTransferStore()
		wantErr := common.NewIncorrectInputError(
			"insufficient shares",
			"transfer-insufficient-shares",
		)

		got, err := store.RecordTransfer(
			t.Context(),
			"fund_1",
			func(_ []domain.Transfer) (domain.Transfer, error) {
				return domain.Transfer{}, wantErr
			},
		)
		require.ErrorIs(t, err, wantErr)
		assert.Zero(t, got)

		list, err := store.ListByFundID(t.Context(), "fund_1")
		require.NoError(t, err)
		assert.Empty(t, list)
	})

	t.Run("returned slice mutations do not corrupt internal store", func(t *testing.T) {
		t.Parallel()

		store := memory.NewTransferStore()
		tr1, err := domain.NewTransfer("transfer_1", "fund_1", "Company A", "Alice", 100, t1)
		require.NoError(t, err)

		_, err = store.RecordTransfer(
			t.Context(),
			"fund_1",
			func(_ []domain.Transfer) (domain.Transfer, error) {
				return tr1, nil
			},
		)
		require.NoError(t, err)

		listed, err := store.ListByFundID(t.Context(), "fund_1")
		require.NoError(t, err)
		listed[0].NumShares = 999999

		reloaded, err := store.ListByFundID(t.Context(), "fund_1")
		require.NoError(t, err)
		assert.Equal(t, 100, reloaded[0].NumShares)
	})
}

func TestTransferStore_ConcurrentAtomicity(t *testing.T) {
	t.Parallel()

	store := memory.NewTransferStore()
	fund, err := domain.NewFund("fund_1", "Company A", 100)
	require.NoError(t, err)

	const workers = 20
	const transferAmount = 10 // Only 10 of 20 workers should succeed (10 * 10 = 100 shares)

	var (
		wg        sync.WaitGroup
		succeeded atomic.Int32
	)
	workerErrors := make(chan error, workers)
	wg.Add(workers)

	for range workers {
		go func() {
			defer wg.Done()

			id, err := store.NextID(t.Context())
			if err != nil {
				workerErrors <- fmt.Errorf("get next ID: %w", err)

				return
			}

			_, err = store.RecordTransfer(
				t.Context(),
				fund.ID,
				func(existing []domain.Transfer) (domain.Transfer, error) {
					ct, err := domain.NewCapTableFromTransfers(fund, existing)
					if err != nil {
						return domain.Transfer{}, err
					}
					if !ct.CanTransfer(fund.Name, transferAmount) {
						return domain.Transfer{}, common.NewIncorrectInputError(
							"insufficient shares",
							"transfer-insufficient-shares",
						)
					}

					return domain.NewTransfer(
						id,
						fund.ID,
						fund.Name,
						"Alice",
						transferAmount,
						time.Now().UTC(),
					)
				},
			)
			if err == nil {
				succeeded.Add(1)
			}
		}()
	}

	wg.Wait()
	close(workerErrors)
	for err := range workerErrors {
		t.Error(err)
	}
	if t.Failed() {
		return
	}

	assert.Equal(t, int32(10), succeeded.Load())

	recorded, err := store.ListByFundID(t.Context(), fund.ID)
	require.NoError(t, err)
	assert.Len(t, recorded, 10)
}
