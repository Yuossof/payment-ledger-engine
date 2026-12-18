-- name: CreateOutboxEvent :one
INSERT INTO outbox_events (event_type, payload)
VALUES ($1, $2)
RETURNING *;


-- name: GetOutboxEvents :many
UPDATE outbox_events
SET status = 'processing'
WHERE id IN (
    SELECT id FROM outbox_events 
    WHERE status = 'pending'
     AND next_retry_at <= NOW()
    ORDER BY created_at ASC
    LIMIT 10
    FOR UPDATE SKIP LOCKED
)
RETURNING id, event_type, payload, retry_count;