-- name: ListAreas :many
SELECT * FROM areas ORDER BY lower(name), id;

-- name: ListActiveAreas :many
SELECT * FROM areas WHERE active ORDER BY lower(name), id;

-- name: ListActiveAreasForUser :many
SELECT a.*
FROM areas a
JOIN user_areas ua ON ua.area_id = a.id
WHERE ua.user_id = $1 AND a.active
ORDER BY lower(a.name), a.id;

-- name: GetArea :one
SELECT * FROM areas WHERE id = $1;

-- name: CountAreasByIDs :one
SELECT count(*) FROM areas WHERE id = ANY(@ids::bigint[]);

-- name: CreateArea :one
INSERT INTO areas (name, kind) VALUES ($1, $2) RETURNING *;

-- name: UpdateArea :one
UPDATE areas SET name = $2, kind = $3, active = $4 WHERE id = $1 RETURNING *;

-- name: ListOffices :many
SELECT o.id, o.area_id, o.name,
       o.holder_id, h.display_name AS holder_name,
       o.deputy_id, d.display_name AS deputy_name
FROM offices o
LEFT JOIN users h ON h.id = o.holder_id
LEFT JOIN users d ON d.id = o.deputy_id
WHERE o.area_id = $1
ORDER BY lower(o.name), o.id;

-- name: GetOffice :one
SELECT o.id, o.area_id, o.name,
       o.holder_id, h.display_name AS holder_name,
       o.deputy_id, d.display_name AS deputy_name
FROM offices o
LEFT JOIN users h ON h.id = o.holder_id
LEFT JOIN users d ON d.id = o.deputy_id
WHERE o.id = $1;

-- name: CreateOffice :one
INSERT INTO offices (area_id, name, holder_id, deputy_id)
VALUES ($1, $2, $3, $4)
RETURNING id;

-- name: UpdateOffice :exec
UPDATE offices SET name = $2, holder_id = $3, deputy_id = $4 WHERE id = $1;

-- name: DeleteOffice :exec
DELETE FROM offices WHERE id = $1;
