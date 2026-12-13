package server_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	connectrpc "connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"
	fundsv1 "github.com/JessBellon/augment-funds/gen/go/augment/funds/v1"
	"github.com/JessBellon/augment-funds/gen/go/augment/funds/v1/fundsv1connect"
	"github.com/JessBellon/augment-funds/internal/server"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHTTPFundServiceWorkflow(t *testing.T) {
	t.Parallel()

	srv, err := server.New(server.Config{})
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, srv.Close()) })

	httpServer := httptest.NewServer(srv.HTTP.Handler)
	t.Cleanup(httpServer.Close)
	client := newFundClient(httpServer.URL)
	ctx := context.Background()

	created, err := client.CreateFund(ctx, &fundsv1.CreateFundRequest{
		Name:        "HTTP Fund",
		TotalShares: 100,
	})
	require.NoError(t, err)
	require.NotNil(t, created.GetFund())
	assert.NotEmpty(t, created.GetFund().GetId())
	assert.Equal(t, "HTTP Fund", created.GetFund().GetName())
	assert.Equal(t, int64(100), created.GetFund().GetTotalShares())
	fundID := created.GetFund().GetId()

	initial, err := client.GetCapTable(ctx, &fundsv1.GetCapTableRequest{FundId: fundID})
	require.NoError(t, err)
	require.Equal(t, []*fundsv1.CapTableRow{
		{Owner: "HTTP Fund", Shares: 100},
	}, initial.GetCapTable().GetRows())

	first, err := client.TransferShares(ctx, &fundsv1.TransferSharesRequest{
		FundId:    fundID,
		FromOwner: "HTTP Fund",
		ToOwner:   "Zed",
		NumShares: 40,
	})
	require.NoError(t, err)
	require.NotNil(t, first.GetTransfer())
	assert.NotEmpty(t, first.GetTransfer().GetId())
	assert.Equal(t, fundID, first.GetTransfer().GetFundId())
	assert.Equal(t, int64(40), first.GetTransfer().GetNumShares())
	require.NotNil(t, first.GetTransfer().GetTimestamp())
	assert.False(t, first.GetTransfer().GetTimestamp().AsTime().IsZero())

	second, err := client.TransferShares(ctx, &fundsv1.TransferSharesRequest{
		FundId:    fundID,
		FromOwner: "Zed",
		ToOwner:   "Amy",
		NumShares: 15,
	})
	require.NoError(t, err)
	require.NotNil(t, second.GetTransfer())
	assert.NotEqual(t, first.GetTransfer().GetId(), second.GetTransfer().GetId())

	rejected, err := client.TransferShares(ctx, &fundsv1.TransferSharesRequest{
		FundId:    fundID,
		FromOwner: "Zed",
		ToOwner:   "Amy",
		NumShares: 26,
	})
	require.Error(t, err)
	assert.Nil(t, rejected)
	assert.Equal(t, connectrpc.CodeFailedPrecondition, connectrpc.CodeOf(err))

	table, err := client.GetCapTable(ctx, &fundsv1.GetCapTableRequest{FundId: fundID})
	require.NoError(t, err)
	require.Equal(t, []string{"Amy", "HTTP Fund", "Zed"}, capTableOwners(table))
	assert.Equal(t, []int64{15, 60, 25}, capTableShares(table))

	history, err := client.ListTransfers(ctx, &fundsv1.ListTransfersRequest{FundId: fundID})
	require.NoError(t, err)
	require.Len(t, history.GetTransfers(), 2)
	assert.Equal(t, first.GetTransfer().GetId(), history.GetTransfers()[0].GetId())
	assert.Equal(t, second.GetTransfer().GetId(), history.GetTransfers()[1].GetId())
}

func TestHTTPSQLitePersistenceAfterServerReopen(t *testing.T) {
	t.Parallel()

	databasePath := filepath.Join(t.TempDir(), "funds.db")
	firstServer, err := server.New(server.Config{
		Storage:    "sqlite",
		SQLitePath: databasePath,
	})
	require.NoError(t, err)

	firstHTTPServer := httptest.NewServer(firstServer.HTTP.Handler)
	firstClient := newFundClient(firstHTTPServer.URL)
	created, err := firstClient.CreateFund(context.Background(), &fundsv1.CreateFundRequest{
		Name:        "Persistent Fund",
		TotalShares: 80,
	})
	require.NoError(t, err)
	fundID := created.GetFund().GetId()

	transfer, err := firstClient.TransferShares(
		context.Background(),
		&fundsv1.TransferSharesRequest{
			FundId:    fundID,
			FromOwner: "Persistent Fund",
			ToOwner:   "Owner",
			NumShares: 30,
		},
	)
	require.NoError(t, err)
	require.NotNil(t, transfer.GetTransfer())
	require.NoError(t, firstServer.Close())
	firstHTTPServer.Close()

	reopened, err := server.New(server.Config{
		Storage:    "sqlite",
		SQLitePath: databasePath,
	})
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, reopened.Close()) })

	reopenedHTTPServer := httptest.NewServer(reopened.HTTP.Handler)
	t.Cleanup(reopenedHTTPServer.Close)
	reopenedClient := newFundClient(reopenedHTTPServer.URL)

	table, err := reopenedClient.GetCapTable(context.Background(), &fundsv1.GetCapTableRequest{
		FundId: fundID,
	})
	require.NoError(t, err)
	require.Equal(t, []string{"Owner", "Persistent Fund"}, capTableOwners(table))
	assert.Equal(t, []int64{30, 50}, capTableShares(table))

	history, err := reopenedClient.ListTransfers(
		context.Background(),
		&fundsv1.ListTransfersRequest{
			FundId: fundID,
		},
	)
	require.NoError(t, err)
	require.Len(t, history.GetTransfers(), 1)
	assert.Equal(t, transfer.GetTransfer().GetId(), history.GetTransfers()[0].GetId())
}

type fundClient struct {
	fundsv1connect.FundServiceClient
}

func newFundClient(baseURL string) *fundClient {
	transport := connecthttp.NewTransport(http.DefaultClient, baseURL)

	return &fundClient{
		FundServiceClient: fundsv1connect.NewFundServiceClient(connectrpc.NewClient(transport)),
	}
}

func capTableOwners(response *fundsv1.GetCapTableResponse) []string {
	owners := make([]string, 0, len(response.GetCapTable().GetRows()))
	for _, row := range response.GetCapTable().GetRows() {
		owners = append(owners, row.GetOwner())
	}

	return owners
}

func capTableShares(response *fundsv1.GetCapTableResponse) []int64 {
	shares := make([]int64, 0, len(response.GetCapTable().GetRows()))
	for _, row := range response.GetCapTable().GetRows() {
		shares = append(shares, row.GetShares())
	}

	return shares
}
