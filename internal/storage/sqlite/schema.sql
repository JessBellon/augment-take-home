CREATE TABLE IF NOT EXISTS funds (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    total_shares INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS transfers (
    id TEXT PRIMARY KEY,
    fund_id TEXT NOT NULL,
    sender TEXT NOT NULL,
    recipient TEXT NOT NULL,
    num_shares INTEGER NOT NULL,
    timestamp TEXT NOT NULL,
    FOREIGN KEY (fund_id) REFERENCES funds(id)
);

CREATE INDEX IF NOT EXISTS transfers_fund_id_idx ON transfers(fund_id);
