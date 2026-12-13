-- name: CreateFund :exec
INSERT INTO funds (id, name, total_shares)
VALUES (?, ?, ?)
ON CONFLICT(id) DO UPDATE SET
    name = excluded.name,
    total_shares = excluded.total_shares;

-- name: GetFund :one
SELECT id, name, total_shares
FROM funds
WHERE id = ?;

-- name: ListTransfersByFundID :many
SELECT id, fund_id, sender, recipient, num_shares, timestamp
FROM transfers
WHERE fund_id = ?
ORDER BY rowid ASC;

-- name: CreateTransfer :exec
INSERT INTO transfers (id, fund_id, sender, recipient, num_shares, timestamp)
VALUES (?, ?, ?, ?, ?, ?);
