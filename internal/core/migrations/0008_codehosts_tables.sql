-- description: The tables of code hosts, their repositories and what links them to items
-- migrate: up
-- Code hosts: accounts, repositories, deliveries and what items link to.

CREATE TABLE code_host_bots (
    host text NOT NULL,
    kind text NOT NULL,
    person_id uuid NOT NULL,
    may_comment boolean DEFAULT false NOT NULL,
    mentionable boolean DEFAULT false NOT NULL,
    retired_at timestamp with time zone,
    CONSTRAINT code_host_bots_check CHECK (((NOT mentionable) OR may_comment)),
    CONSTRAINT code_host_bots_person_id_key UNIQUE (person_id),
    CONSTRAINT code_host_bots_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id)
);
CREATE UNIQUE INDEX code_host_bots_current ON code_host_bots (host) WHERE (retired_at IS NULL);

CREATE TABLE code_host_sites (
    kind text NOT NULL,
    name text NOT NULL,
    installation_id bigint,
    address text NOT NULL,
    CONSTRAINT code_host_sites_installation_id_check CHECK ((installation_id > 0)),
    CONSTRAINT code_host_sites_pkey PRIMARY KEY (kind)
);

CREATE TABLE code_host_people (
    site text NOT NULL,
    person_id uuid NOT NULL,
    login text NOT NULL,
    CONSTRAINT code_host_people_pkey PRIMARY KEY (site, person_id),
    CONSTRAINT code_host_people_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE,
    CONSTRAINT code_host_people_site_fkey FOREIGN KEY (site) REFERENCES code_host_sites(kind) ON DELETE CASCADE
);

CREATE TABLE code_hosts (
    id uuid NOT NULL,
    kind text NOT NULL,
    name text NOT NULL,
    address text NOT NULL,
    login text NOT NULL,
    encrypted_token bytea NOT NULL,
    encrypted_secret bytea NOT NULL,
    last_rejected_at timestamp with time zone,
    app boolean DEFAULT false NOT NULL,
    CONSTRAINT code_hosts_address_key UNIQUE (address),
    CONSTRAINT code_hosts_pkey PRIMARY KEY (id)
);
CREATE UNIQUE INDEX code_hosts_app_kind ON code_hosts (kind) WHERE app;

CREATE TABLE code_host_accounts (
    host_id uuid NOT NULL,
    person_id uuid NOT NULL,
    login text NOT NULL,
    encrypted_token bytea NOT NULL,
    CONSTRAINT code_host_accounts_pkey PRIMARY KEY (host_id, person_id),
    CONSTRAINT code_host_accounts_host_id_fkey FOREIGN KEY (host_id) REFERENCES code_hosts(id) ON DELETE CASCADE,
    CONSTRAINT code_host_accounts_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE
);

CREATE TABLE code_host_deliveries (
    host_id uuid NOT NULL,
    delivery text NOT NULL,
    received_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT code_host_deliveries_delivery_check CHECK ((delivery ~ '^[A-Za-z0-9._:-]{1,100}$'::text)),
    CONSTRAINT code_host_deliveries_pkey PRIMARY KEY (host_id, delivery),
    CONSTRAINT code_host_deliveries_host_id_fkey FOREIGN KEY (host_id) REFERENCES code_hosts(id) ON DELETE CASCADE
);
CREATE INDEX code_host_deliveries_received_at ON code_host_deliveries (received_at);

CREATE TABLE code_host_repositories (
    host_id uuid NOT NULL,
    repository_id bigint NOT NULL,
    name text NOT NULL,
    hook_id bigint NOT NULL,
    last_event text,
    last_event_at timestamp with time zone,
    own_secret boolean DEFAULT true NOT NULL,
    CONSTRAINT code_host_repositories_repository_id_check CHECK ((repository_id > 0)),
    CONSTRAINT code_host_repositories_pkey PRIMARY KEY (host_id, repository_id),
    CONSTRAINT code_host_repositories_host_id_fkey FOREIGN KEY (host_id) REFERENCES code_hosts(id) ON DELETE CASCADE
);

CREATE TABLE item_code_links (
    item_id uuid NOT NULL,
    object_id bigint NOT NULL,
    source text NOT NULL,
    dismissed boolean DEFAULT false NOT NULL,
    changed_by uuid,
    at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT item_code_links_pkey1 PRIMARY KEY (item_id, object_id),
    CONSTRAINT item_code_links_changed_by_fkey1 FOREIGN KEY (changed_by) REFERENCES people(id) ON DELETE SET NULL,
    CONSTRAINT item_code_links_item_id_fkey1 FOREIGN KEY (item_id) REFERENCES work_items(id) ON DELETE CASCADE,
    CONSTRAINT item_code_links_object_id_fkey FOREIGN KEY (object_id) REFERENCES code_host_objects(id) ON DELETE CASCADE
);
CREATE INDEX item_code_links_object ON item_code_links (object_id);

CREATE TABLE project_repositories (
    project_id uuid NOT NULL,
    host text NOT NULL,
    repository_id bigint NOT NULL,
    name text DEFAULT ''::text NOT NULL,
    installation_id bigint,
    unreachable_at timestamp with time zone,
    added_by uuid,
    added_at timestamp with time zone DEFAULT now() NOT NULL,
    host_id uuid GENERATED ALWAYS AS (
CASE
    WHEN ((installation_id IS NULL) AND (host ~ '^[0-9a-f]{8}-[0-9a-f]{4}-'::text)) THEN (host)::uuid
    ELSE NULL::uuid
END) STORED,
    link_pull_requests boolean DEFAULT false NOT NULL,
    link_issues boolean DEFAULT false NOT NULL,
    link_branches boolean DEFAULT false NOT NULL,
    link_commits boolean DEFAULT false NOT NULL,
    CONSTRAINT project_repositories_installation_id_check CHECK ((installation_id > 0)),
    CONSTRAINT project_repositories_reach_check CHECK (((host ~ '^[0-9a-f]{8}-[0-9a-f]{4}-'::text) AND ((installation_id IS NOT NULL) OR (unreachable_at IS NULL)))),
    CONSTRAINT project_repositories_repository_id_check CHECK ((repository_id > 0)),
    CONSTRAINT project_repositories_pkey PRIMARY KEY (project_id, host, repository_id),
    CONSTRAINT project_repositories_added_by_fkey FOREIGN KEY (added_by) REFERENCES people(id) ON DELETE SET NULL,
    CONSTRAINT project_repositories_hook_fkey FOREIGN KEY (host_id, repository_id) REFERENCES code_host_repositories(host_id, repository_id) ON DELETE CASCADE,
    CONSTRAINT project_repositories_project_id_fkey FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE
);
CREATE INDEX project_repositories_source_idx ON project_repositories (host, repository_id);

-- migrate: down
DROP TABLE project_repositories,
 item_code_links,
 code_host_repositories,
 code_host_deliveries,
 code_host_accounts,
 code_hosts,
 code_host_people,
 code_host_sites,
 code_host_bots;
