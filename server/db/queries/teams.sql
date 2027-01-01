-- name: CreateTeam :exec
INSERT INTO teams (id, name, provider, source, created) VALUES (?, ?, ?, ?, ?);

-- name: Team :one
SELECT id, name, provider, source, epoch, stale, version, servers, keys FROM teams WHERE id = ?;

-- name: ListTeams :many
SELECT id, name, provider, source, epoch, stale, version, servers, keys FROM teams ORDER BY created, id;

-- name: ListGroupTeams :many
SELECT id, name, source FROM teams WHERE provider = ? AND source != '';

-- name: DeleteTeam :execrows
DELETE FROM teams WHERE id = ?;

-- name: TeamVault :one
SELECT version, sealed FROM teams WHERE id = ?;

-- name: SaveTeamVault :execrows
UPDATE teams SET version = sqlc.arg(version), sealed = sqlc.arg(sealed), servers = sqlc.arg(servers), keys = sqlc.arg(keys)
WHERE id = sqlc.arg(id) AND version = sqlc.arg(expected) AND epoch = sqlc.arg(epoch);

-- name: RotateTeamVault :execrows
UPDATE teams SET version = sqlc.arg(version), sealed = sqlc.arg(sealed), servers = sqlc.arg(servers), keys = sqlc.arg(keys), epoch = epoch + 1, stale = 0
WHERE id = sqlc.arg(id) AND version = sqlc.arg(expected) AND epoch = sqlc.arg(epoch);

-- name: MarkTeamStale :exec
UPDATE teams SET stale = 1 WHERE id = ? AND epoch > 0;

-- name: MarkPersonTeamsStale :exec
UPDATE teams SET stale = 1 WHERE epoch > 0 AND id IN (SELECT team FROM team_people WHERE person = ?);

-- name: ListTeamPeople :many
SELECT p.team, p.person, p.access, p.epoch, COALESCE(k.public, x'') AS public FROM team_people p LEFT JOIN person_keys k ON k.person = p.person ORDER BY p.rowid;

-- name: PersonTeams :many
SELECT t.id, t.name, t.epoch, t.stale, t.version, p.access, p.epoch AS granted, p.sealed
FROM team_people p JOIN teams t ON t.id = p.team WHERE p.person = ? ORDER BY t.created, t.id;

-- name: TeamAccess :one
SELECT access, epoch FROM team_people WHERE team = ? AND person = ?;

-- name: CountPersonTeams :one
SELECT COUNT(*) FROM team_people WHERE person = ?;

-- name: AddTeamPerson :execrows
INSERT INTO team_people (team, person, access) VALUES (?, ?, ?) ON CONFLICT (team, person) DO NOTHING;

-- name: SetTeamAccess :execrows
UPDATE team_people SET access = ? WHERE team = ? AND person = ?;

-- name: DeleteTeamPerson :execrows
DELETE FROM team_people WHERE team = ? AND person = ?;

-- name: DeletePersonTeams :exec
DELETE FROM team_people WHERE person = ?;

-- name: GrantTeamKey :execrows
UPDATE team_people SET epoch = sqlc.arg(epoch), sealed = sqlc.arg(sealed)
WHERE team_people.team = sqlc.arg(team) AND team_people.person = sqlc.arg(person) AND team_people.epoch < sqlc.arg(epoch)
AND EXISTS (SELECT 1 FROM person_keys k WHERE k.person = sqlc.arg(person) AND k.public = sqlc.arg(public))
AND EXISTS (SELECT 1 FROM teams t WHERE t.id = sqlc.arg(team) AND t.epoch = sqlc.arg(epoch));

-- name: DropTeamKey :exec
UPDATE team_people SET epoch = 0, sealed = x'' WHERE team = ? AND person = ?;

-- name: DropTeamKeys :exec
UPDATE team_people SET epoch = 0, sealed = x'' WHERE person = ?;

-- name: PersonKey :one
SELECT public FROM person_keys WHERE person = ?;

-- name: SavePersonKey :exec
INSERT INTO person_keys (person, public) VALUES (?, ?) ON CONFLICT (person) DO UPDATE SET public = excluded.public;

-- name: DeletePersonKey :exec
DELETE FROM person_keys WHERE person = ?;

-- name: SaveMemberGroups :exec
UPDATE members SET sso_groups = ? WHERE id = ?;
