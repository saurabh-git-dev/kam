-- description: The tables of backups and admin notices
-- migrate: up
-- Backups, where they go, and notices to admins.

CREATE TABLE admin_notices (
    id bigint GENERATED ALWAYS AS IDENTITY,
    kind text NOT NULL,
    title text NOT NULL,
    body text DEFAULT ''::text NOT NULL,
    link text DEFAULT ''::text NOT NULL,
    at timestamp with time zone DEFAULT now() NOT NULL,
    dismissed_at timestamp with time zone,
    CONSTRAINT admin_notices_body_check CHECK ((length(body) <= 2000)),
    CONSTRAINT admin_notices_kind_check CHECK (((length(kind) >= 1) AND (length(kind) <= 40))),
    CONSTRAINT admin_notices_title_check CHECK (((length(title) >= 1) AND (length(title) <= 200))),
    CONSTRAINT admin_notices_pkey PRIMARY KEY (id)
);
CREATE UNIQUE INDEX admin_notices_open ON admin_notices (kind) WHERE (dismissed_at IS NULL);

CREATE TABLE backup_runs (
    kind text NOT NULL,
    started_at timestamp with time zone,
    finished_at timestamp with time zone,
    ok_at timestamp with time zone,
    error text DEFAULT ''::text NOT NULL,
    detail text DEFAULT ''::text NOT NULL,
    requested_at timestamp with time zone,
    notified_at timestamp with time zone,
    CONSTRAINT backup_runs_kind_check CHECK ((kind = ANY (ARRAY['database'::text, 'files'::text]))),
    CONSTRAINT backup_runs_pkey PRIMARY KEY (kind)
);
INSERT INTO backup_runs (kind, started_at, finished_at, ok_at, error, detail, requested_at, notified_at) VALUES ('database', NULL, NULL, NULL, '', '', NULL, NULL);
INSERT INTO backup_runs (kind, started_at, finished_at, ok_at, error, detail, requested_at, notified_at) VALUES ('files', NULL, NULL, NULL, '', '', NULL, NULL);

CREATE TABLE backup_settings (
    one boolean DEFAULT true NOT NULL,
    database_on boolean DEFAULT false NOT NULL,
    database_every_hours integer DEFAULT 12 NOT NULL,
    keep_by text DEFAULT 'days'::text NOT NULL,
    keep_days integer DEFAULT 14 NOT NULL,
    keep_count integer DEFAULT 14 NOT NULL,
    files_on boolean DEFAULT false NOT NULL,
    files_every_hours integer DEFAULT 12 NOT NULL,
    files_same_storage boolean DEFAULT true NOT NULL,
    sealed_passphrase bytea,
    changed_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT backup_settings_database_every_hours_check CHECK (((database_every_hours >= 1) AND (database_every_hours <= 168))),
    CONSTRAINT backup_settings_files_every_hours_check CHECK (((files_every_hours >= 1) AND (files_every_hours <= 168))),
    CONSTRAINT backup_settings_keep_by_check CHECK ((keep_by = ANY (ARRAY['days'::text, 'count'::text]))),
    CONSTRAINT backup_settings_keep_count_check CHECK (((keep_count >= 1) AND (keep_count <= 1000))),
    CONSTRAINT backup_settings_keep_days_check CHECK (((keep_days >= 1) AND (keep_days <= 3650))),
    CONSTRAINT backup_settings_one_check CHECK (one),
    CONSTRAINT backup_settings_pkey PRIMARY KEY (one)
);
INSERT INTO backup_settings (one, database_on, database_every_hours, keep_by, keep_days, keep_count, files_on, files_every_hours, files_same_storage, sealed_passphrase, changed_at) VALUES (true, false, 12, 'days', 14, 14, false, 12, true, NULL, now());

CREATE TABLE backup_storages (
    purpose text NOT NULL,
    endpoint text NOT NULL,
    bucket text NOT NULL,
    region text DEFAULT ''::text NOT NULL,
    prefix text DEFAULT ''::text NOT NULL,
    addressing text DEFAULT 'path'::text NOT NULL,
    access_key text NOT NULL,
    sealed_secret bytea NOT NULL,
    CONSTRAINT backup_storages_addressing_check CHECK ((addressing = ANY (ARRAY['path'::text, 'virtual'::text]))),
    CONSTRAINT backup_storages_prefix_check CHECK ((length(prefix) <= 200)),
    CONSTRAINT backup_storages_purpose_check CHECK ((purpose = ANY (ARRAY['database'::text, 'files'::text]))),
    CONSTRAINT backup_storages_pkey PRIMARY KEY (purpose)
);

CREATE TABLE missing_backup_files (
    key text NOT NULL,
    gone_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT missing_backup_files_pkey PRIMARY KEY (key)
);

-- migrate: down
DROP TABLE missing_backup_files,
 backup_storages,
 backup_settings,
 backup_runs,
 admin_notices;
