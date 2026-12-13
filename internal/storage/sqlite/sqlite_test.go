package sqlite_test

import (
	"sync"
	"sync/atomic"
	"testing"

	"github.com/JessBellon/augment-funds/internal/app"
	"github.com/JessBellon/augment-funds/internal/common"
	"github.com/JessBellon/augment-funds/internal/domain"
	sqlitestorage "github.com/JessBellon/augment-funds/internal/storage/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestService(t *testing.T) (*app.Service, func()) {
	t.Helper()

	db, err := sqlitestorage.Open(":memory:")
	require.NoError(t, err)

	return app.NewService(
			sqlitestorage.NewFundStore(db),
			sqlitestorage.NewTransferStore(db),
		), func() {
			require.NoError(t, db.Close())
		}
}

func TestSQLiteServiceRoundTrip(t *testing.T) {
	t.Parallel()

	service, cleanup := newTestService(t)
	defer cleanup()

	fund, err := service.CreateFund(t.Context(), "Company A", 100)
	require.NoError(t, err)

	_, err = service.TransferShares(t.Context(), fund.ID, "Company A", "Alice", 40)
	require.NoError(t, err)

	capTable, err := service.GetCapTable(t.Context(), fund.ID)
	require.NoError(t, err)
	assert.Equal(t, 60, capTable["Company A"].Shares)
	assert.Equal(t, 40, capTable["Alice"].Shares)

	history, err := service.ListTransfers(t.Context(), fund.ID)
	require.NoError(t, err)
	require.Len(t, history, 1)
	assert.Equal(t, "Company A", history[0].From)
	assert.Equal(t, "Alice", history[0].To)
}

func TestSQLiteTransferAtomicity(t *testing.T) {
	t.Parallel()

	service, cleanup := newTestService(t)
	defer cleanup()

	fund, err := service.CreateFund(t.Context(), "Company A", 100)
	require.NoError(t, err)

	const workers = 20
	var (
		wg        sync.WaitGroup
		succeeded atomic.Int32
	)
	errors := make(chan error, workers)
	wg.Add(workers)

	for range workers {
		go func() {
			defer wg.Done()
			_, err := service.TransferShares(
				t.Context(),
				fund.ID,
				"Company A",
				"Alice",
				10,
			)
			if err == nil {
				succeeded.Add(1)
			} else {
				errors <- err
			}
		}()
	}

	wg.Wait()

	assert.Equal(t, int32(10), succeeded.Load())
	close(errors)
	for err := range errors {
		var slugErr common.SlugErrorer
		require.ErrorAs(t, err, &slugErr)
		assert.Equal(t, "transfer-insufficient-shares", slugErr.Slug())
	}

	history, err := service.ListTransfers(t.Context(), fund.ID)
	require.NoError(t, err)
	assert.Len(t, history, 10)
	capTable, err := service.GetCapTable(t.Context(), fund.ID)
	require.NoError(t, err)
	assert.Equal(t, 0, capTable["Company A"].Shares)
	assert.Equal(t, 100, capTable["Alice"].Shares)
}

func TestSQLiteFailedTransferIsNotPersisted(t *testing.T) {
	t.Parallel()

	service, cleanup := newTestService(t)
	defer cleanup()

	fund, err := service.CreateFund(t.Context(), "Company A", 100)
	require.NoError(t, err)

	_, err = service.TransferShares(t.Context(), fund.ID, fund.Name, "Alice", 101)
	var slugErr common.SlugErrorer
	require.ErrorAs(t, err, &slugErr)
	assert.Equal(t, "transfer-insufficient-shares", slugErr.Slug())

	history, err := service.ListTransfers(t.Context(), fund.ID)
	require.NoError(t, err)
	assert.Empty(t, history)
}

func TestSQLiteFundNotFound(t *testing.T) {
	t.Parallel()

	service, cleanup := newTestService(t)
	defer cleanup()

	_, err := service.GetCapTable(t.Context(), "missing")

	var slugErr common.SlugErrorer
	require.ErrorAs(t, err, &slugErr)
	assert.Equal(t, "fund-not-found", slugErr.Slug())
}

func TestSQLiteStoreOverwriteAndPersistence(t *testing.T) {
	t.Parallel()

	path := t.TempDir() + "/funds.db"
	db, err := sqlitestorage.Open(path)
	require.NoError(t, err)

	funds := sqlitestorage.NewFundStore(db)
	initial, err := domain.NewFund("fund_1", "Company A", 100)
	require.NoError(t, err)
	require.NoError(t, funds.Save(t.Context(), initial))

	updated, err := domain.NewFund("fund_1", "Company B", 200)
	require.NoError(t, err)
	require.NoError(t, funds.Save(t.Context(), updated))

	got, err := funds.Get(t.Context(), "fund_1")
	require.NoError(t, err)
	assert.Equal(t, updated, got)
	require.NoError(t, db.Close())

	reopened, err := sqlitestorage.Open(path)
	require.NoError(t, err)
	defer func() {
		require.NoError(t, reopened.Close())
	}()

	got, err = sqlitestorage.NewFundStore(reopened).Get(t.Context(), "fund_1")
	require.NoError(t, err)
	assert.Equal(t, updated, got)
}

func TestSQLiteTransferHistoryPersistsAfterReopen(t *testing.T) {
	t.Parallel()

	path := t.TempDir() + "/funds.db"
	db, err := sqlitestorage.Open(path)
	require.NoError(t, err)

	service := app.NewService(
		sqlitestorage.NewFundStore(db),
		sqlitestorage.NewTransferStore(db),
	)
	fund, err := service.CreateFund(t.Context(), "Company A", 100)
	require.NoError(t, err)

	transfer, err := service.TransferShares(t.Context(), fund.ID, "Company A", "Alice", 40)
	require.NoError(t, err)
	require.NoError(t, db.Close())

	reopened, err := sqlitestorage.Open(path)
	require.NoError(t, err)
	defer func() {
		require.NoError(t, reopened.Close())
	}()

	service = app.NewService(
		sqlitestorage.NewFundStore(reopened),
		sqlitestorage.NewTransferStore(reopened),
	)

	history, err := service.ListTransfers(t.Context(), fund.ID)
	require.NoError(t, err)
	require.Len(t, history, 1)
	assert.Equal(t, transfer.ID, history[0].ID)
	assert.Equal(t, fund.ID, history[0].FundID)
	assert.Equal(t, "Company A", history[0].From)
	assert.Equal(t, "Alice", history[0].To)
	assert.Equal(t, 40, history[0].NumShares)

	capTable, err := service.GetCapTable(t.Context(), fund.ID)
	require.NoError(t, err)
	assert.Equal(t, 60, capTable["Company A"].Shares)
	assert.Equal(t, 40, capTable["Alice"].Shares)
}
