CREATE TABLE IF NOT EXISTS accounts (
    id       TEXT PRIMARY KEY NOT NULL,
    name     TEXT NOT NULL CHECK (name <> ''),
    name_key TEXT NOT NULL UNIQUE CHECK (name_key <> ''),
    balance  INTEGER NOT NULL DEFAULT 0 CHECK (balance >= 0)
) STRICT;
