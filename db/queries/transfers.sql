-- name: CreateTransfer :one
INSERT INTO transfers (from_account_id, to_account_id, amount)
VALUES ($1, $2, $3)
RETURNING *;

-- name: GetAccountTransfers :many
SELECT 
    t.id,
    t.from_account_id,
    sender.account_name AS sender_name,
    t.to_account_id,
    receiver.account_name AS receiver_name,
    t.amount,
    sender.currency,
    t.status,
    t.created_at
FROM 
    transfers t 
INNER JOIN accounts sender ON t.from_account_id = sender.id
INNER JOIN accounts receiver ON t.to_account_id = receiver.id
WHERE t.from_account_id = $1 OR t.to_account_id = $1
ORDER BY t.created_at DESC;