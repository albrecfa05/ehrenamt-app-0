-- name: CountUsers :one
SELECT count(*) FROM users;

-- name: LockAccounts :exec
SELECT pg_advisory_xact_lock(727100);

-- name: CreateUser :one
INSERT INTO users (username, display_name, password_hash, role, must_change_password)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: GetUserByID :one
SELECT * FROM users WHERE id = $1;

-- name: GetUserByUsername :one
SELECT * FROM users WHERE username = $1;

-- name: ListUsers :many
SELECT * FROM users ORDER BY lower(display_name), id;

-- name: UpdateUser :one
UPDATE users SET display_name = $2, role = $3, active = $4
WHERE id = $1
RETURNING *;

-- name: SetUserPassword :exec
UPDATE users SET password_hash = $2, must_change_password = $3 WHERE id = $1;

-- name: TouchUserLogin :exec
UPDATE users SET last_login_at = now() WHERE id = $1;

-- name: CountActiveAdmins :one
SELECT count(*) FROM users WHERE role = 'admin' AND active;

-- name: ListUserAreaIDs :many
SELECT area_id FROM user_areas WHERE user_id = $1 ORDER BY area_id;

-- name: ListAllUserAreas :many
SELECT user_id, area_id FROM user_areas ORDER BY user_id, area_id;

-- name: DeleteUserAreas :exec
DELETE FROM user_areas WHERE user_id = $1;

-- name: AddUserAreas :exec
INSERT INTO user_areas (user_id, area_id)
SELECT @user_id::bigint, unnest(@area_ids::bigint[]);
