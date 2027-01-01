-- name: CountSync :exec
INSERT INTO syncs (hour, count, last) VALUES (sqlc.arg(hour), 1, sqlc.arg(last))
ON CONFLICT (hour) DO UPDATE SET count = count + 1, last = excluded.last;

-- name: ListSyncs :many
SELECT * FROM syncs WHERE hour >= ? ORDER BY hour;

-- name: DeleteOldSyncs :exec
DELETE FROM syncs WHERE hour < ?;

-- name: ListSignIns :many
SELECT CAST(at / 3600 * 3600 AS INTEGER) AS hour, CAST(SUM(action = 'signed-in') AS INTEGER) AS entered, CAST(SUM(action = 'refused') AS INTEGER) AS refused
FROM events WHERE at >= ? AND action IN ('signed-in', 'refused') GROUP BY 1 ORDER BY 1;
