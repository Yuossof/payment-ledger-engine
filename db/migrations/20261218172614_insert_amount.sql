-- +goose Up
UPDATE accounts SET balance = 250000000;

-- +goose Down
SELECT 'down SQL query';
