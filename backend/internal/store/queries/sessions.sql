-- name: CreateSession :exec
INSERT INTO sessions (token_hash, user_id, expires_at, user_agent, ip)
VALUES ($1, $2, $3, $4, $5);

-- name: GetSessionUser :one
SELECT sqlc.embed(u)
FROM sessions s
JOIN users u ON u.id = s.user_id
WHERE s.token_hash = $1 AND s.expires_at > now() AND u.active;

-- name: DeleteSession :exec
DELETE FROM sessions WHERE token_hash = $1;

-- name: DeleteUserSessions :exec
DELETE FROM sessions WHERE user_id = $1;

-- name: DeleteOtherUserSessions :exec
DELETE FROM sessions WHERE user_id = $1 AND token_hash <> $2;

-- name: DeleteExpiredSessions :exec
DELETE FROM sessions WHERE expires_at <= now();

-- name: RecordLoginFailure :exec
INSERT INTO login_failures (username, ip) VALUES ($1, $2);

-- name: CountRecentLoginFailures :one
SELECT
    count(*) FILTER (WHERE username = @username)::bigint AS by_username,
    count(*) FILTER (WHERE ip = @ip)::bigint AS by_ip
FROM login_failures
WHERE occurred_at > @since AND (username = @username OR ip = @ip);

-- name: ClearLoginFailures :exec
DELETE FROM login_failures WHERE username = $1;

-- name: DeleteLoginFailuresBefore :exec
DELETE FROM login_failures WHERE occurred_at < $1;
