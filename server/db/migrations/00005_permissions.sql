ALTER TABLE accounts ADD COLUMN permissions TEXT NOT NULL DEFAULT '';
ALTER TABLE members ADD COLUMN permissions TEXT NOT NULL DEFAULT '';

UPDATE accounts SET role = 'member', permissions = 'people,sign-in,activity' WHERE role = 'admin';
UPDATE members SET role = 'member', permissions = 'people,sign-in,activity' WHERE role = 'admin';
UPDATE links SET role = 'member';
UPDATE accounts SET role = 'admin' WHERE role = 'owner';
UPDATE members SET role = 'admin' WHERE role = 'owner';

CREATE TABLE logo (
    id   INTEGER PRIMARY KEY CHECK (id = 1),
    hash TEXT NOT NULL,
    data BLOB NOT NULL
);
