ALTER TABLE members ADD COLUMN sso_groups TEXT NOT NULL DEFAULT '[]';

CREATE TABLE teams (
    id       TEXT PRIMARY KEY,
    name     TEXT NOT NULL,
    provider TEXT NOT NULL,
    source   TEXT NOT NULL,
    created  INTEGER NOT NULL,
    epoch    INTEGER NOT NULL DEFAULT 0,
    stale    INTEGER NOT NULL DEFAULT 0,
    version  TEXT NOT NULL DEFAULT '',
    sealed   BLOB NOT NULL DEFAULT x'',
    servers  INTEGER NOT NULL DEFAULT 0,
    keys     INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE team_people (
    team   TEXT NOT NULL REFERENCES teams (id) ON DELETE CASCADE,
    person TEXT NOT NULL,
    access TEXT NOT NULL,
    epoch  INTEGER NOT NULL DEFAULT 0,
    sealed BLOB NOT NULL DEFAULT x'',
    PRIMARY KEY (team, person)
);

CREATE INDEX team_people_person ON team_people (person);

CREATE TABLE person_keys (
    person TEXT PRIMARY KEY,
    public BLOB NOT NULL
);
