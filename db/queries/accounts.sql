-- name: CreateAccount :one
INSERT INTO accounts (account_name, owner_id, currency)
VALUES ($1, $2, $3)
RETURNING *;

-- name: GetAccountByID :one
SELECT * FROM accounts WHERE id = $1;

-- name: GetAccountsByOwnerID :many
SELECT * FROM accounts WHERE owner_id = $1
ORDER BY created_at DESC;