-- name: CreateSession :exec
INSERT INTO sessions (id, client, person, secret, previous, expires, upstream, checked) VALUES (?, ?, ?, ?, ?, ?, ?, ?);

-- name: Session :one
SELECT * FROM sessions WHERE id = ?;

-- name: RotateSession :execrows
UPDATE sessions SET secret = sqlc.arg(next), previous = sqlc.arg(used), expires = sqlc.arg(expires)
WHERE id = sqlc.arg(id) AND secret = sqlc.arg(current);

-- name: MoveCheck :execrows
UPDATE sessions SET checked = sqlc.arg(next) WHERE id = sqlc.arg(id) AND checked = sqlc.arg(current);

-- name: SaveUpstream :exec
UPDATE sessions SET upstream = ? WHERE id = ?;

-- name: DeleteSession :exec
DELETE FROM sessions WHERE id = ?;

-- name: DeletePersonSessions :exec
DELETE FROM sessions WHERE person = ?;

-- name: DeleteExpiredSessions :exec
DELETE FROM sessions WHERE expires < ?;
