-- name: ListEnabledChecks :many
SELECT * FROM checks WHERE enabled ORDER BY id;

-- name: InsertResults :copyfrom
INSERT INTO results (check_id, at, status, latency_ms, error) VALUES ($1, $2, $3, $4, $5);
