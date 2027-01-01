-- name: CreateLink :exec
INSERT INTO links (id, secret, kind, account, email, name, role, expires) VALUES (?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT (kind, email) DO UPDATE SET secret = excluded.secret, account = excluded.account, name = excluded.name, role = excluded.role, expires = excluded.expires;

-- name: LinkBySecret :one
SELECT * FROM links WHERE secret = ?;

-- name: LinkByID :one
SELECT * FROM links WHERE id = ? AND kind = ?;

-- name: LinkByEmail :one
SELECT * FROM links WHERE email = ? AND kind = ?;

-- name: ListLinks :many
SELECT * FROM links WHERE kind = ? ORDER BY name;

-- name: TakeLink :execrows
DELETE FROM links WHERE id = ? AND secret = ?;

-- name: DeleteLink :execrows
DELETE FROM links WHERE id = ? AND kind = ?;

-- name: DeleteAccountLinks :exec
DELETE FROM links WHERE account = ?;
