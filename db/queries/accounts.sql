-- name: CreateAccount :one
INSERT INTO accounts (account_name, owner_id, currency)
VALUES ($1, $2, $3)
RETURNING *;

-- name: DeductBalance :execrows
UPDATE accounts SET balance = balance - $1
WHERE id = $2 AND balance >= $1;

-- name: AddBalance :execrows
UPDATE accounts SET balance = balance + $1
WHERE id = $2;

-- name: GetAccountByID :one
SELECT * FROM accounts WHERE id = $1;

-- name: GetAccountsByOwnerID :many
SELECT * FROM accounts WHERE owner_id = $1
ORDER BY created_at DESC;