-- name: ListSettings :many
SELECT * FROM settings;

-- name: SaveSetting :exec
INSERT INTO settings (name, value) VALUES (?, ?) ON CONFLICT (name) DO UPDATE SET value = excluded.value;

-- name: ListProviders :many
SELECT * FROM providers ORDER BY created, id;

-- name: SaveProvider :exec
INSERT INTO providers (id, name, issuer, client_id, secret, allow, created) VALUES (?, ?, ?, ?, ?, ?, ?)
ON CONFLICT (id) DO UPDATE SET name = excluded.name, issuer = excluded.issuer, client_id = excluded.client_id, secret = excluded.secret, allow = excluded.allow;

-- name: SetProviderSecret :execrows
UPDATE providers SET secret = ? WHERE id = ?;

-- name: DeleteProvider :execrows
DELETE FROM providers WHERE id = ?;

-- name: DeleteProviders :exec
DELETE FROM providers;
