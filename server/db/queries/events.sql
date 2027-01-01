-- name: CreateEvent :exec
INSERT INTO events (at, actor, action, subject) VALUES (?, ?, ?, ?);

-- name: ListEvents :many
SELECT * FROM events ORDER BY id DESC LIMIT ?;

-- name: DeleteOldEvents :exec
DELETE FROM events WHERE at < ?;
