-- name: InsertAuditEntry :exec
INSERT INTO audit_log (actor_id, actor_name, action, entity_type, entity_id, area_id, summary, details)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8);

-- name: ListAuditEntries :many
SELECT * FROM audit_log
WHERE sqlc.narg(before)::bigint IS NULL OR id < sqlc.narg(before)::bigint
ORDER BY id DESC
LIMIT @max_rows;
