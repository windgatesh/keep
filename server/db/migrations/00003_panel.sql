ALTER TABLE accounts ADD COLUMN name TEXT NOT NULL DEFAULT '';
ALTER TABLE accounts ADD COLUMN role TEXT NOT NULL DEFAULT 'member';
ALTER TABLE accounts ADD COLUMN totp BLOB NOT NULL DEFAULT x'';
ALTER TABLE accounts ADD COLUMN totp_step INTEGER NOT NULL DEFAULT 0;

ALTER TABLE members ADD COLUMN role TEXT NOT NULL DEFAULT 'member';

ALTER TABLE sessions ADD COLUMN device TEXT NOT NULL DEFAULT '';
ALTER TABLE sessions ADD COLUMN system TEXT NOT NULL DEFAULT '';
ALTER TABLE sessions ADD COLUMN version TEXT NOT NULL DEFAULT '';
ALTER TABLE sessions ADD COLUMN seen INTEGER NOT NULL DEFAULT 0;

CREATE TABLE settings (
    name  TEXT PRIMARY KEY,
    value TEXT NOT NULL
);

CREATE TABLE providers (
    id        TEXT PRIMARY KEY,
    name      TEXT NOT NULL,
    issuer    TEXT NOT NULL,
    client_id TEXT NOT NULL,
    secret    TEXT NOT NULL,
    allow     TEXT NOT NULL,
    created   INTEGER NOT NULL
);

CREATE TABLE links (
    id      TEXT PRIMARY KEY,
    secret  BLOB NOT NULL UNIQUE,
    kind    TEXT NOT NULL,
    account TEXT NOT NULL,
    email   TEXT NOT NULL COLLATE NOCASE,
    name    TEXT NOT NULL,
    role    TEXT NOT NULL,
    expires INTEGER NOT NULL,
    UNIQUE (kind, email)
);

CREATE TABLE visits (
    secret  BLOB PRIMARY KEY,
    client  TEXT NOT NULL,
    person  TEXT NOT NULL,
    expires INTEGER NOT NULL
);

CREATE INDEX visits_person ON visits (person);

CREATE TABLE events (
    id      INTEGER PRIMARY KEY,
    at      INTEGER NOT NULL,
    actor   TEXT NOT NULL,
    action  TEXT NOT NULL,
    subject TEXT NOT NULL
);
