CREATE EXTENSION IF NOT EXISTS btree_gist;
CREATE TABLE IF NOT EXISTS events (
 id text PRIMARY KEY, title text NOT NULL, owner_id text NOT NULL, description text NOT NULL,
 starts timestamptz NOT NULL, ends timestamptz NOT NULL CHECK (ends > starts),
 reminder_ns bigint CHECK (reminder_ns >= 0),
 EXCLUDE USING gist (owner_id WITH =, tstzrange(starts, ends, '[)') WITH &&)
);
CREATE INDEX IF NOT EXISTS events_start ON events(starts);
