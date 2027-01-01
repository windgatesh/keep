-- name: CreateSession :exec
INSERT INTO sessions (id, client, person, secret, previous, expires, upstream, checked, device, system, version, seen) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: Session :one
SELECT * FROM sessions WHERE id = ?;

-- name: ListSessions :many
SELECT id, client, person, device, system, version, seen FROM sessions WHERE expires >= ? ORDER BY seen DESC;

-- name: RotateSession :execrows
UPDATE sessions SET secret = sqlc.arg(next), previous = sqlc.arg(used), expires = sqlc.arg(expires), seen = sqlc.arg(seen)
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
