-- name: CreateAccount :exec
INSERT INTO accounts (id, username, name, role, salt, password, created) VALUES (?, ?, ?, ?, ?, ?, ?);

-- name: AccountByName :one
SELECT * FROM accounts WHERE username = ?;

-- name: AccountByID :one
SELECT * FROM accounts WHERE id = ?;

-- name: ListAccounts :many
SELECT * FROM accounts ORDER BY username;

-- name: SetPassword :exec
UPDATE accounts SET salt = ?, password = ? WHERE id = ?;

-- name: SetAccountRole :execrows
UPDATE accounts SET role = ? WHERE id = ?;

-- name: SetAccountPermissions :execrows
UPDATE accounts SET permissions = ? WHERE id = ?;

-- name: SaveCode :execrows
UPDATE accounts SET totp = sqlc.arg(totp), totp_step = sqlc.arg(step)
WHERE id = sqlc.arg(id) AND totp_step < sqlc.arg(step) AND (totp = sqlc.arg(totp) OR totp = x'');

-- name: ForgetCode :exec
UPDATE accounts SET totp = x'', totp_step = 0 WHERE id = ?;

-- name: DeleteAccount :exec
DELETE FROM accounts WHERE id = ?;

-- name: CountAdmins :one
SELECT (SELECT COUNT(*) FROM accounts a WHERE a.role = 'admin') + (SELECT COUNT(*) FROM members m WHERE m.role = 'admin');
