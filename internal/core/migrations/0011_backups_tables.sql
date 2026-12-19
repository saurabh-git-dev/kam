-- description: The tables of backups and admin notices
-- migrate: up
-- Backups, where they go, and notices to admins.

CREATE TABLE backup_settings (
    one boolean DEFAULT true PRIMARY KEY,
    database_on boolean DEFAULT false NOT NULL,
    database_every_hours integer DEFAULT 12 NOT NULL,
    keep_by text DEFAULT 'days' NOT NULL,
    keep_days integer DEFAULT 14 NOT NULL,
    keep_count integer DEFAULT 14 NOT NULL,
    files_on boolean DEFAULT false NOT NULL,
    files_every_hours integer DEFAULT 12 NOT NULL,
    files_same_storage boolean DEFAULT true NOT NULL,
    sealed_passphrase bytea,
    changed_at timestamp with time zone DEFAULT now() NOT NULL,
    CHECK ((database_every_hours >= 1) AND (database_every_hours <= 168)),
    CHECK ((files_every_hours >= 1) AND (files_every_hours <= 168)),
    CHECK (keep_by IN ('days', 'count')),
    CHECK ((keep_count >= 1) AND (keep_count <= 1000)),
    CHECK ((keep_days >= 1) AND (keep_days <= 3650)),
    CHECK (one)
);

CREATE TABLE backup_storages (
    purpose text PRIMARY KEY,
    endpoint text NOT NULL,
    bucket text NOT NULL,
    region text DEFAULT '' NOT NULL,
    prefix text DEFAULT '' NOT NULL,
    addressing text DEFAULT 'path' NOT NULL,
    access_key text NOT NULL,
    sealed_secret bytea NOT NULL,
    CHECK (addressing IN ('path', 'virtual')),
    CHECK (length(prefix) <= 200),
    CHECK (purpose IN ('database', 'files'))
);

CREATE TABLE backup_runs (
    kind text PRIMARY KEY,
    started_at timestamp with time zone,
    finished_at timestamp with time zone,
    ok_at timestamp with time zone,
    error text DEFAULT '' NOT NULL,
    detail text DEFAULT '' NOT NULL,
    requested_at timestamp with time zone,
    notified_at timestamp with time zone,
    CHECK (kind IN ('database', 'files'))
);

CREATE TABLE backup_files_gone (
    key text PRIMARY KEY,
    gone_at timestamp with time zone DEFAULT now() NOT NULL
);

CREATE TABLE admin_notices (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    kind text NOT NULL,
    title text NOT NULL,
    body text DEFAULT '' NOT NULL,
    link text DEFAULT '' NOT NULL,
    at timestamp with time zone DEFAULT now() NOT NULL,
    dismissed_at timestamp with time zone,
    CHECK (length(body) <= 2000),
    CHECK ((length(kind) >= 1) AND (length(kind) <= 40)),
    CHECK ((length(title) >= 1) AND (length(title) <= 200))
);
CREATE UNIQUE INDEX admin_notices_open ON admin_notices (kind) WHERE (dismissed_at IS NULL);

INSERT INTO backup_settings DEFAULT VALUES;
INSERT INTO backup_runs (kind) VALUES
    ('database'),
    ('files');

-- migrate: down
DROP TABLE IF EXISTS admin_notices CASCADE;
DROP TABLE IF EXISTS backup_files_gone CASCADE;
DROP TABLE IF EXISTS backup_runs CASCADE;
DROP TABLE IF EXISTS backup_storages CASCADE;
DROP TABLE IF EXISTS backup_settings CASCADE;
