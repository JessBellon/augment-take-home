# Augment Fund Cap Table

A small Go application for tracking share ownership in an Augment Fund. It supports creating funds, recording ownership transfers, and calculating the current cap table from transfer history.

## Requirements

- Go 1.27 or later
- [mise](https://mise.jdx.dev/) is optional, but can install the pinned Go and tools declared in `mise.toml`

## Build and test

```sh
go build ./...
go test -race ./...
```

Or, with mise:

```sh
mise install --locked
mise run test
```

When SQL schema and query files are added with a sqlc configuration, generate Go code with:

```sh
mise exec -- sqlc generate
```

The tests cover fund and transfer validation, cap table calculations, insufficient-balance transfers, and concurrent transfers that must not overdraw an owner.

## Dev container

Open the repository in VS Code and choose **Reopen in Container**. The image includes Go 1.27.5, installed from the version and architecture-specific checksums in `mise.lock`; post-create setup uses mise to install the remaining locked tools, without downloading Go again. Local development and CI continue to use mise to install Go and the other pinned tools. Docker or another compatible Dev Container runtime is required; no database service is needed for the current in-memory tests.

## Use

This repository currently provides a Go application/domain library; it does not include a command-line executable, HTTP server, or external database. The example below can be used from a Go package within this module (the implementation lives under Go's `internal` package boundary):

```go
package main

import (
	"context"
	"fmt"

	"github.com/JessBellon/augment-funds/internal/app"
	"github.com/JessBellon/augment-funds/internal/storage/memory"
)

func main() {
	ctx := context.Background()
	funds := memory.NewFundStore()
	transfers := memory.NewTransferStore()
	service := app.NewService(funds, transfers)

	fund, err := service.CreateFund(ctx, "Augment Fund Alpha", 1000)
	if err != nil {
		panic(err)
	}

	if _, err := service.TransferShares(ctx, fund.ID, fund.Name, "Bob", 300); err != nil {
		panic(err)
	}
	if _, err := service.TransferShares(ctx, fund.ID, "Bob", "Alice", 100); err != nil {
		panic(err)
	}

	capTable, err := service.GetCapTable(ctx, fund.ID)
	if err != nil {
		panic(err)
	}
	for _, owner := range []string{fund.Name, "Bob", "Alice"} {
		row := capTable[owner]
		fmt.Printf("%s: %d shares (last updated %s)\n",
			row.Owner, row.Shares, row.LastTimestamp.Format("2006-01-02T15:04:05Z07:00"))
	}

	history, err := service.ListTransfers(ctx, fund.ID)
	if err != nil {
		panic(err)
	}
	for _, transfer := range history {
		fmt.Printf("%s -> %s: %d shares at %s\n",
			transfer.From, transfer.To, transfer.NumShares, transfer.Timestamp)
	}
}
```

The resulting balances are 700 shares for Augment Fund Alpha, 200 for Bob, and 100 for Alice. Transfers are listed in the order they were recorded.

## Design and assumptions

- A fund is identified by a UUID and has a name and a fixed total share count.
- A new fund initially owns all of its shares under its own name. Transfers can move shares from that initial owner to investors.
- Owners are identified by their names. A recipient is added to the cap table when they receive their first transfer; a sender must already hold enough shares.
- Transfers must involve different, non-empty owners and move at least one share. A transfer cannot exceed the sender's current balance.
- The cap table is derived by replaying the fund's transfer history. Each row reports the owner's current shares and the timestamp of their most recent transfer; the initial owner's timestamp is unset until a transfer occurs.
- Transfer history is returned in the order transfers were recorded. The service validates that the fund exists before returning its history.
- The in-memory stores are safe for concurrent use, but data is lost when the process exits.
- SQLite stores use sqlc-generated queries. Open a file-backed or in-memory database with `sqlite.Open("fund.db")` or `sqlite.Open(":memory:")`, pass the resulting `*sql.DB` to `sqlite.NewFundStore` and `sqlite.NewTransferStore`, and close it when finished. SQL schema and query sources live in `internal/storage/sqlite/schema.sql` and `queries.sql`; regenerate the Go code with `sqlc generate`.

## Planned features

- [ ] Add Protocol Buffers definitions and Buf-based HTTP and gRPC code generation.
- [ ] Add end-to-end tests for the generated HTTP and gRPC interfaces.
- [x] Add a SQLite-backed storage option using sqlc-generated queries.

## AI usage

The initial implementation was completed without AI assistance. AI tools were used to help with subsequent enhancements and documentation.
