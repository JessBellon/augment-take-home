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

func TestRunWaitsForActiveRequestsBeforeClosingSQLite(t *testing.T) {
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

	select {
	case err := <-runDone:
		t.Fatalf("Run returned before active request completed: %v", err)
	default:
	}

	close(allowRequestReturn)
	require.ErrorIs(t, <-runDone, context.DeadlineExceeded)
	<-requestReturned
	require.Error(t, <-requestDone)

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
