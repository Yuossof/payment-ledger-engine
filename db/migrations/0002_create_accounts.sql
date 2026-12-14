-- +goose Up
CREATE TABLE IF NOT EXISTS accounts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    account_name VARCHAR(50) NOT NULL DEFAULT 'unknown',
    owner_id UUID NOT NULL REFERENCES users (id) ON DELETE RESTRICT,
    currency VARCHAR(10) NOT NULL DEFAULT 'USD',
    balance BIGINT NOT NULL DEFAULT 0 CHECK (balance >= 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (owner_id, currency)
);

CREATE INDEX IF NOT EXISTS idx_accounts_owner_id ON accounts(owner_id);

-- +goose Down
DROP TABLE IF EXISTS accounts;