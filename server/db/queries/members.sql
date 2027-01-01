-- name: SaveMember :one
INSERT INTO members (id, provider, issuer, subject, name, email, created) VALUES (?, ?, ?, ?, ?, ?, ?)
ON CONFLICT (issuer, subject) DO UPDATE SET provider = excluded.provider, name = excluded.name, email = excluded.email
RETURNING id;

-- name: MemberByID :one
SELECT * FROM members WHERE id = ?;

-- name: ListMembers :many
SELECT * FROM members ORDER BY provider, name;

-- name: DeleteMember :execrows
DELETE FROM members WHERE id = ?;

-- name: SetMemberRole :execrows
UPDATE members SET role = ? WHERE id = ?;

-- name: SetMemberPermissions :execrows
UPDATE members SET permissions = ? WHERE id = ?;
