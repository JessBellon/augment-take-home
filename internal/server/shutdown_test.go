//nolint:testpackage // This test must replace the internal handler to control shutdown timing.
package server

import (
	"context"
	"net"
	"net/http"
	"path/filepath"
	"testing"
	"time"

	sqlitestore "github.com/JessBellon/augment-funds/internal/storage/sqlite"
	"github.com/stretchr/testify/require"
)

func TestRunDoesNotCloseSQLiteBeforeActiveRequestReturns(t *testing.T) {
	t.Parallel()

	addr := freeTCPAddress(t)
	databasePath := filepath.Join(t.TempDir(), "funds.db")
	srv, err := New(Config{
		Addr:       addr,
		Storage:    sqliteStorage,
		SQLitePath: databasePath,
	})
	require.NoError(t, err)

	requestStarted := make(chan struct{})
	requestCanceled := make(chan struct{})
	allowRequestReturn := make(chan struct{})
	requestReturned := make(chan struct{})
	srv.handler = http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		close(requestStarted)
		<-r.Context().Done()
		close(requestCanceled)
		<-allowRequestReturn
		close(requestReturned)
	})

	runContext, cancelRun := context.WithCancel(context.Background())
	runDone := make(chan error, 1)
	go func() {
		runDone <- srv.Run(runContext, 10*time.Millisecond)
	}()

	request, err := http.NewRequestWithContext(
		context.Background(),
		http.MethodGet,
		"http://"+addr,
		nil,
	)
	require.NoError(t, err)
	requestDone := make(chan error, 1)
	go func() {
		response, requestErr := http.DefaultClient.Do(request)
		if response != nil {
			_ = response.Body.Close()
		}
		requestDone <- requestErr
	}()

	<-requestStarted
	cancelRun()
	<-requestCanceled

	require.ErrorIs(t, <-runDone, context.DeadlineExceeded)
	select {
	case <-requestReturned:
		t.Fatal("active request returned before it was released")
	default:
	}

	close(allowRequestReturn)
	<-requestReturned
	require.Error(t, <-requestDone)

	require.NoError(t, srv.Close())
	reopened, err := sqlitestore.Open(databasePath)
	require.NoError(t, err)
	require.NoError(t, reopened.Close())
}

func TestRunReturnsAfterForcedShutdownWhileHandlerRemainsActive(t *testing.T) {
	t.Parallel()

	addr := freeTCPAddress(t)
	databasePath := filepath.Join(t.TempDir(), "funds.db")
	srv, err := New(Config{
		Addr:            addr,
		Storage:         sqliteStorage,
		SQLitePath:      databasePath,
		ShutdownTimeout: 10 * time.Millisecond,
	})
	require.NoError(t, err)

	requestStarted := make(chan struct{})
	allowRequestReturn := make(chan struct{})
	srv.handler = http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		close(requestStarted)
		<-allowRequestReturn
	})

	runContext, cancelRun := context.WithCancel(context.Background())
	runDone := make(chan error, 1)
	go func() {
		runDone <- srv.Run(runContext, 10*time.Millisecond)
	}()

	request, err := http.NewRequestWithContext(
		context.Background(),
		http.MethodGet,
		"http://"+addr,
		nil,
	)
	require.NoError(t, err)
	go func() {
		response, requestErr := http.DefaultClient.Do(request)
		if response != nil {
			_ = response.Body.Close()
		}
		_ = requestErr
	}()

	<-requestStarted
	cancelRun()

	select {
	case err := <-runDone:
		require.ErrorIs(t, err, context.DeadlineExceeded)
	case <-time.After(time.Second):
		t.Fatal("Run did not return after forced shutdown")
	}

	close(allowRequestReturn)
	require.NoError(t, srv.Close())

	reopened, err := sqlitestore.Open(databasePath)
	require.NoError(t, err)
	require.NoError(t, reopened.Close())
}

func freeTCPAddress(t *testing.T) string {
	t.Helper()

	listener, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)
	address := listener.Addr().String()
	require.NoError(t, listener.Close())

	return address
}
