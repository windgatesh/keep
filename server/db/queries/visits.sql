-- name: CreateVisit :exec
INSERT INTO visits (secret, client, person, expires) VALUES (?, ?, ?, ?);

-- name: Visit :one
SELECT * FROM visits WHERE secret = ?;

-- name: DeleteVisit :exec
DELETE FROM visits WHERE secret = ?;

-- name: DeletePersonVisits :exec
DELETE FROM visits WHERE person = ?;

-- name: DeleteExpiredVisits :exec
DELETE FROM visits WHERE expires < ?;
