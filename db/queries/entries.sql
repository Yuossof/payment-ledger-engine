-- name: CreateEntry :exec
INSERT INTO entries (account_id, transfer_id, amount)
VALUES ($1, $2, $3)
RETURNING *;
