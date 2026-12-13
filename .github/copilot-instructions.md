# Copilot Instructions

## Repository overview

This is a Go library for modeling an augment fund's share ownership and transfer history. It has no executable, HTTP server, CLI, or persistent database; consumers use the packages under `internal`.

The main flow is:

- `internal/domain` owns entities, repository interfaces, invariant constructors, and cap-table replay.
- `internal/app` implements use cases and coordinates the repository interfaces.
- `internal/storage/memory` provides thread-safe in-memory implementations of the domain repositories.
- `internal/common` defines the application's structured error types.

Funds start with all shares assigned to the fund's own name. `Service.TransferShares` validates the current balance while holding the transfer-store write lock, appends the transfer, and lets `GetCapTable` derive balances by replaying recorded transfers. `TransferStore.RecordTransfer` is the concurrency boundary: repository callbacks receive a snapshot, validate or construct the transfer, and return it only if the write should be committed.

## Build, test, lint, and format

Go 1.27 is required. Prefer `mise` for installing and running project tools: it provides the configured Go and tool versions and the repository's standard tasks. The Dev Container in `.devcontainer/` installs these tools from `mise.toml` and `mise.lock`; use `mise install --locked` to preserve the locked versions. Do not install Go or sqlc separately. Use direct tool commands only when mise is unavailable or a task is not exposed through a mise task.

```sh
mise install --locked
mise run test
mise run lint
mise run format
mise run mut-test
```

sqlc is pinned in mise, but this repository does not yet have SQL schema/query files or a sqlc configuration. When those are added, generate code with `mise exec -- sqlc generate`.

Equivalent direct commands:

```sh
go build ./...
go test -race ./...
golangci-lint run --verbose
golangci-lint fmt --verbose
gremlins run ./...
```

Run one package or test directly:

```sh
go test -race ./internal/domain
go test -race ./internal/app -run 'TestService_CreateFund'
go test -race ./internal/domain -run 'TestNewCapTableFromTransfers/no_transfers'
```

CI runs `mise run test` on pull requests and pushes to `main`. Pre-commit hooks configured by `hk.pkl` also run formatting, linting, whitespace, workflow, and module tidiness checks; conventional commit messages are required for commit messages.

## Key conventions

- New domain objects must be created through `domain.NewFund` and `domain.NewTransfer`; they enforce required IDs/names, share bounds, sender-recipient differences, and timestamps.
- Repository contracts belong in `internal/domain`; implementations live in `internal/storage`. Preserve the compile-time interface assertions in the memory stores.
- Store transfers by `domain.FundID` and return transfer history in append/recording order. `ListByFundID` must isolate internal state from callers, as `TransferStore` does with `slices.Clone`.
- Transfers are atomic. Use `TransferRepository.RecordTransfer` rather than separately loading and appending transfer data when the operation changes balances.
- Cap-table calculations replay the transfer history from the fund's initial share pool. Do not maintain a separate persisted balance; `NewCapTableFromTransfers` is the source of derived balances.
- Use `time.Now().UTC()` for application-created transfer timestamps. Preserve zero timestamps only for the initial fund-owner cap-table row.
- Domain validation and insufficient-balance failures use `common.SlugError`/`common.SlugErrorer`, with stable slugs such as `fund-not-found`, `fund-missing-name`, and `transfer-insufficient-shares`.
- Tests are external test packages (`domain_test`, `app_test`, `memory_test`) and use `t.Parallel()` plus testify's `assert` and `require`. Concurrency tests should verify both success counts and final balances.
- Enforce transfer invariants in `domain.NewTransfer` and in relevant service operations. Update `NewCapTableFromTransfers` only for invariants it is responsible for checking, such as available sender balance during replay.
