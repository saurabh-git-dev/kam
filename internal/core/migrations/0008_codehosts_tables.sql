-- description: The tables of code hosts, their repositories and what links them to items
-- migrate: up
-- Code hosts: accounts, repositories, deliveries and what items link to.

CREATE TABLE code_hosts (
    id uuid PRIMARY KEY,
    kind text NOT NULL,
    name text NOT NULL,
    address text NOT NULL UNIQUE,
    login text NOT NULL,
    encrypted_token bytea NOT NULL,
    encrypted_secret bytea NOT NULL,
    last_rejected_at timestamp with time zone
);

CREATE TABLE code_host_accounts (
    host_id uuid NOT NULL REFERENCES code_hosts(id) ON DELETE CASCADE,
    person_id uuid NOT NULL REFERENCES people(id) ON DELETE CASCADE,
    login text NOT NULL,
    encrypted_token bytea NOT NULL,
    PRIMARY KEY (host_id, person_id)
);

CREATE TABLE code_host_repositories (
    host_id uuid NOT NULL REFERENCES code_hosts(id) ON DELETE CASCADE,
    repository_id bigint NOT NULL,
    name text NOT NULL,
    hook_id bigint NOT NULL,
    last_event text,
    last_event_at timestamp with time zone,
    own_secret boolean DEFAULT true NOT NULL,
    CHECK (repository_id > 0),
    PRIMARY KEY (host_id, repository_id)
);

CREATE TABLE code_host_items (
    repository_id bigint NOT NULL,
    number bigint NOT NULL,
    kind text NOT NULL,
    title text NOT NULL,
    state text NOT NULL,
    source_updated_at timestamp with time zone NOT NULL,
    host text NOT NULL,
    CHECK (kind IN ('issue', 'pull_request')),
    CONSTRAINT code_host_items_number_check CHECK ((number > 0) OR ((number < 0) AND (kind = 'pull_request') AND (host ~ '^[0-9a-f]{8}-[0-9a-f]{4}-'))),
    CHECK (repository_id > 0),
    CHECK (state IN ('open', 'draft', 'closed', 'merged')),
    PRIMARY KEY (host, repository_id, number)
);

CREATE TABLE item_code_refs (
    item_id uuid NOT NULL REFERENCES work_items(id) ON DELETE CASCADE,
    host_id uuid NOT NULL REFERENCES code_hosts(id) ON DELETE CASCADE,
    repository_id bigint NOT NULL,
    kind text NOT NULL,
    ref text NOT NULL,
    title text NOT NULL,
    at timestamp with time zone DEFAULT now() NOT NULL,
    dismissed boolean DEFAULT false NOT NULL,
    CHECK (kind IN ('branch', 'commit')),
    PRIMARY KEY (item_id, host_id, repository_id, kind, ref)
);
CREATE INDEX item_code_refs_ref ON item_code_refs (host_id, repository_id, kind, ref);

CREATE TABLE item_code_activity (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    item_id uuid NOT NULL REFERENCES work_items(id) ON DELETE CASCADE,
    repository_id bigint NOT NULL,
    number bigint NOT NULL,
    actor uuid REFERENCES people(id) ON DELETE SET NULL,
    automatic boolean NOT NULL,
    linked boolean NOT NULL,
    at timestamp with time zone DEFAULT clock_timestamp() NOT NULL,
    host text NOT NULL,
    completed boolean DEFAULT false NOT NULL,
    FOREIGN KEY (host, repository_id, number) REFERENCES code_host_items(host, repository_id, number) ON DELETE CASCADE
);
CREATE INDEX item_code_activity_item ON item_code_activity (item_id, at DESC);
CREATE INDEX item_code_activity_subject ON item_code_activity (repository_id, number);

CREATE TABLE item_code_links (
    item_id uuid NOT NULL REFERENCES work_items(id) ON DELETE CASCADE,
    repository_id bigint NOT NULL,
    number bigint NOT NULL,
    source text NOT NULL,
    dismissed boolean DEFAULT false NOT NULL,
    changed_by uuid REFERENCES people(id) ON DELETE SET NULL,
    host text NOT NULL,
    CHECK (source IN ('mention', 'manual')),
    PRIMARY KEY (item_id, host, repository_id, number),
    FOREIGN KEY (host, repository_id, number) REFERENCES code_host_items(host, repository_id, number) ON DELETE CASCADE
);
CREATE INDEX item_code_links_subject ON item_code_links (repository_id, number);

CREATE TABLE code_host_deliveries (
    host_id uuid NOT NULL REFERENCES code_hosts(id) ON DELETE CASCADE,
    delivery text NOT NULL,
    received_at timestamp with time zone DEFAULT now() NOT NULL,
    CHECK (delivery ~ '^[A-Za-z0-9._:-]{1,100}$'),
    PRIMARY KEY (host_id, delivery)
);
CREATE INDEX code_host_deliveries_received_at ON code_host_deliveries (received_at);

CREATE TABLE code_host_bots (
    host text PRIMARY KEY,
    kind text NOT NULL,
    person_id uuid NOT NULL UNIQUE REFERENCES people(id),
    may_comment boolean DEFAULT false NOT NULL,
    mentionable boolean DEFAULT false NOT NULL,
    CHECK ((NOT mentionable) OR may_comment)
);

CREATE TABLE project_repositories (
    project_id uuid NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    host text NOT NULL,
    host_id uuid GENERATED ALWAYS AS (
CASE
    WHEN (host ~ '^[0-9a-f]{8}-[0-9a-f]{4}-') THEN (host)::uuid
    ELSE NULL::uuid
END) STORED,
    repository_id bigint NOT NULL,
    name text DEFAULT '' NOT NULL,
    installation_id bigint,
    unreachable_at timestamp with time zone,
    added_by uuid REFERENCES people(id) ON DELETE SET NULL,
    added_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT project_repositories_site_check CHECK (((NOT (host ~ '^[0-9a-f]{8}-[0-9a-f]{4}-')) = (installation_id IS NOT NULL)) AND ((NOT (host ~ '^[0-9a-f]{8}-[0-9a-f]{4}-')) OR (unreachable_at IS NULL))),
    CHECK (installation_id > 0),
    CHECK (repository_id > 0),
    PRIMARY KEY (project_id, host, repository_id),
    CONSTRAINT project_repositories_hook_fkey FOREIGN KEY (host_id, repository_id) REFERENCES code_host_repositories(host_id, repository_id) ON DELETE CASCADE
);
CREATE INDEX project_repositories_source_idx ON project_repositories (host, repository_id);

-- The sites kam reaches through an app of its own, such as GitHub, by their kind: the integration keeps its row
-- while its app is registered, with the installation it reaches the site through. A site's key among the hosts of
-- items and repositories is its kind; a connected host's is its ID.
CREATE TABLE code_host_sites (
    kind text PRIMARY KEY,
    name text NOT NULL,
    installation_id bigint,
    CHECK (installation_id > 0)
);

-- Who people are at a site, by the login of the account they linked there: the integration of the site keeps these
-- rows, for imports to match people.
CREATE TABLE code_host_people (
    site text NOT NULL REFERENCES code_host_sites(kind) ON DELETE CASCADE,
    person_id uuid NOT NULL REFERENCES people(id) ON DELETE CASCADE,
    login text NOT NULL,
    PRIMARY KEY (site, person_id)
);

-- migrate: down
DROP TABLE IF EXISTS code_host_people CASCADE;
DROP TABLE IF EXISTS code_host_sites CASCADE;
DROP TABLE IF EXISTS project_repositories CASCADE;
DROP TABLE IF EXISTS code_host_bots CASCADE;
DROP TABLE IF EXISTS code_host_deliveries CASCADE;
DROP TABLE IF EXISTS item_code_links CASCADE;
DROP TABLE IF EXISTS item_code_activity CASCADE;
DROP TABLE IF EXISTS item_code_refs CASCADE;
DROP TABLE IF EXISTS code_host_items CASCADE;
DROP TABLE IF EXISTS code_host_repositories CASCADE;
DROP TABLE IF EXISTS code_host_accounts CASCADE;
DROP TABLE IF EXISTS code_hosts CASCADE;
