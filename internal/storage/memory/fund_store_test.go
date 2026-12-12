package memory_test

import (
	"fmt"
	"sync"
	"testing"

	"github.com/JessBellon/augment-funds/internal/common"
	"github.com/JessBellon/augment-funds/internal/domain"
	"github.com/JessBellon/augment-funds/internal/storage/memory"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFundStore_NextID(t *testing.T) {
	t.Parallel()

	store := memory.NewFundStore()

	id1, err := store.NextID(t.Context())
	require.NoError(t, err)
	assert.Equal(t, "fund_1", id1)

	id2, err := store.NextID(t.Context())
	require.NoError(t, err)
	assert.Equal(t, "fund_2", id2)
}

func TestFundStore_SaveAndGet(t *testing.T) {
	t.Parallel()

	t.Run("saves and retrieves fund by ID", func(t *testing.T) {
		t.Parallel()

		store := memory.NewFundStore()
		want, err := domain.NewFund("fund_1", "Company A", 1000)
		require.NoError(t, err)

		require.NoError(t, store.Save(t.Context(), want))

		got, err := store.Get(t.Context(), "fund_1")
		require.NoError(t, err)
		assert.Equal(t, want, got)
	})

	t.Run("overwrites existing fund with same ID", func(t *testing.T) {
		t.Parallel()

		store := memory.NewFundStore()

		initial, err := domain.NewFund("fund_1", "Company A", 1000)
		require.NoError(t, err)
		require.NoError(t, store.Save(t.Context(), initial))

		updated, err := domain.NewFund("fund_1", "Company A Renamed", 2000)
		require.NoError(t, err)
		require.NoError(t, store.Save(t.Context(), updated))

		got, err := store.Get(t.Context(), "fund_1")
		require.NoError(t, err)
		assert.Equal(t, updated, got)
	})

	t.Run("returns slug error when fund does not exist", func(t *testing.T) {
		t.Parallel()

		store := memory.NewFundStore()

		got, err := store.Get(t.Context(), "missing_id")
		assert.Zero(t, got)

		var slugErr common.SlugErrorer
		require.ErrorAs(t, err, &slugErr)
		assert.Equal(t, "fund-not-found", slugErr.Slug())
	})
}

func TestFundStore_ConcurrentAccess(t *testing.T) {
	t.Parallel()

	store := memory.NewFundStore()
	const workers = 50

	var wg sync.WaitGroup
	wg.Add(workers)

	ids := make([]string, workers)
	workerErrors := make(chan error, workers)
	for i := range workers {
		go func(idx int) {
			defer wg.Done()

			id, err := store.NextID(t.Context())
			if err != nil {
				workerErrors <- fmt.Errorf("worker %d: get next ID: %w", idx, err)

				return
			}
			ids[idx] = id

			fund, err := domain.NewFund(id, "Company", 100)
			if err != nil {
				workerErrors <- fmt.Errorf("worker %d: create fund: %w", idx, err)

				return
			}

			if err := store.Save(t.Context(), fund); err != nil {
				workerErrors <- fmt.Errorf("worker %d: save fund: %w", idx, err)

				return
			}

			got, err := store.Get(t.Context(), id)
			if err != nil {
				workerErrors <- fmt.Errorf("worker %d: get fund: %w", idx, err)

				return
			}
			if got != fund {
				workerErrors <- fmt.Errorf("worker %d: got fund %+v, want %+v", idx, got, fund) //nolint: err113
			}
		}(i)
	}

	wg.Wait()
	close(workerErrors)
	for err := range workerErrors {
		t.Error(err)
	}
	if t.Failed() {
		return
	}

	// Verify all generated IDs were unique under concurrent calls.
	unique := make(map[string]struct{}, workers)
	for _, id := range ids {
		unique[id] = struct{}{}
	}
	assert.Len(t, unique, workers)
}
