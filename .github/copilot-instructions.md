# Copilot Instructions

## Repository overview

This is a Go application for modeling an augment fund's share ownership and transfer history. It includes a runnable Connect v2 HTTP server under `cmd/server`; consumers use the packages under `internal`. Storage implementations include memory and SQLite.

The main flow is:

- `internal/domain` owns entities, repository interfaces, invariant constructors, and cap-table replay.
- `internal/app` implements use cases and coordinates the repository interfaces.
- `internal/storage/memory` provides thread-safe in-memory implementations of the domain repositories.
- `internal/storage/sqlite` provides SQLite implementations backed by sqlc-generated queries.
- `internal/common` defines the application's structured error types.
- `internal/server` wires storage, the application service, and the generated Connect HTTP routes; `cmd/server` provides the runnable entrypoint.
- `proto/augment/funds/v1` defines the Connect v2 API contract; generated Go code lives under `gen/go`.

Funds start with all shares assigned to the fund's own name. `Service.TransferShares` validates the current balance inside `TransferRepository.RecordTransfer`, appends the transfer, and lets `GetCapTable` derive balances by replaying recorded transfers. `RecordTransfer` is the concurrency boundary: repository callbacks receive a snapshot, validate or construct the transfer, and return it only if the write should be committed. Implementations must serialize this operation (the memory store uses a lock and SQLite uses a transaction).

## Build, test, lint, and format

Go 1.27 is required. Run Go build and test commands directly when that toolchain is available; use the pinned mise tools for other project tasks when available.

```sh
go test -race ./...
go build ./...
```

Generate Protobuf and Connect v2 code with the pinned tools documented in the README, then run `buf generate`. Keep generated files under `gen/go` checked in and regenerate them when editing files under `proto/`.

Run one package or test directly:

```sh
go test -race ./internal/domain
go test -race ./internal/app -run 'TestService_CreateFund'
go test -race ./internal/domain -run 'TestNewCapTableFromTransfers/no_transfers'
```

CI runs `mise run test` on pull requests and pushes to `main`. Pre-commit hooks configured by `hk.pkl` also run formatting, linting, whitespace, workflow, and module tidiness checks; conventional commit messages are required for commit messages.

## Key conventions

- New domain objects must be created through `domain.NewFund` and `domain.NewTransfer`; they enforce required IDs/names, share bounds, sender-recipient differences, and timestamps.
- Repository contracts belong in `internal/domain`; implementations live in `internal/storage`. Preserve compile-time interface assertions in each repository implementation.
- SQLite persistence uses sqlc; keep SQL in `internal/storage/sqlite/queries.sql` and `schema.sql`, and run sqlc generation after query or schema changes. Do not add raw CRUD SQL to repository implementations.
- Store transfers by `domain.FundID` and return transfer history in append/recording order. `ListByFundID` must isolate internal state from callers, as `TransferStore` does with `slices.Clone`.
- Transfers are atomic. Use `TransferRepository.RecordTransfer` rather than separately loading and appending transfer data when the operation changes balances.
- Cap-table calculations replay the transfer history from the fund's initial share pool. Do not maintain a separate persisted balance; `NewCapTableFromTransfers` is the source of derived balances.
- Use `time.Now().UTC()` for application-created transfer timestamps. Preserve zero timestamps only for the initial fund-owner cap-table row.
- Domain validation and insufficient-balance failures use `common.SlugError`/`common.SlugErrorer`, with stable slugs such as `fund-not-found`, `fund-missing-name`, and `transfer-insufficient-shares`.
- Tests are external test packages (`domain_test`, `app_test`, `memory_test`) and use `t.Parallel()` plus testify's `assert` and `require`. Concurrency tests should verify both success counts and final balances.
- Enforce transfer invariants in `domain.NewTransfer` and in relevant service operations. Update `NewCapTableFromTransfers` only for invariants it is responsible for checking, such as available sender balance during replay.
