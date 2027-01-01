CREATE TABLE members (
    id       TEXT PRIMARY KEY,
    provider TEXT NOT NULL,
    issuer   TEXT NOT NULL,
    subject  TEXT NOT NULL,
    name     TEXT NOT NULL,
    email    TEXT NOT NULL,
    created  INTEGER NOT NULL,
    UNIQUE (issuer, subject)
);

DROP TABLE sessions;

CREATE TABLE sessions (
    id       TEXT PRIMARY KEY,
    client   TEXT NOT NULL,
    person   TEXT NOT NULL,
    secret   BLOB NOT NULL,
    previous BLOB NOT NULL,
    expires  INTEGER NOT NULL,
    upstream TEXT NOT NULL,
    checked  INTEGER NOT NULL
);

CREATE INDEX sessions_person ON sessions (person);
