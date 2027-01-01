-- name: SaveLogo :exec
INSERT INTO logo (id, hash, data) VALUES (1, ?, ?) ON CONFLICT (id) DO UPDATE SET hash = excluded.hash, data = excluded.data;

-- name: Logo :one
SELECT data FROM logo WHERE id = 1;

-- name: LogoHash :one
SELECT hash FROM logo WHERE id = 1;

-- name: DeleteLogo :exec
DELETE FROM logo;
