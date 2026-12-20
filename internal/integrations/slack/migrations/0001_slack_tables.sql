-- description: The tables of Slack: the connection, accounts, tracked threads, files and messages
-- needs: core/0036_notifications_reaction_notes
-- migrate: up
-- Slack: the app, linked accounts, tracked threads and what kam posts.

CREATE TABLE slack_app_configurations (
    one boolean DEFAULT true PRIMARY KEY,
    encrypted_access_token bytea NOT NULL,
    encrypted_refresh_token bytea NOT NULL,
    expires_at timestamp with time zone NOT NULL,
    CHECK (one)
);

CREATE TABLE slack_install_states (
    person_id uuid PRIMARY KEY REFERENCES people(id) ON DELETE CASCADE,
    config_id uuid NOT NULL,
    state_hash bytea NOT NULL,
    expires_at timestamp with time zone NOT NULL
);

CREATE TABLE slack_pending_apps (
    one boolean DEFAULT true PRIMARY KEY,
    config_id uuid DEFAULT gen_random_uuid() NOT NULL,
    app_id text NOT NULL,
    client_id text NOT NULL,
    encrypted_client_secret bytea NOT NULL,
    encrypted_signing_secret bytea NOT NULL,
    CHECK (one)
);

CREATE TABLE slack_workspace_connections (
    one boolean DEFAULT true PRIMARY KEY,
    team_id text NOT NULL,
    team_name text NOT NULL,
    bot_id text NOT NULL,
    encrypted_token bytea NOT NULL,
    verified_at timestamp with time zone DEFAULT now() NOT NULL,
    encrypted_signing_secret bytea,
    CHECK (one)
);

CREATE TABLE slack_account_challenges (
    one boolean DEFAULT true NOT NULL REFERENCES slack_workspace_connections(one) ON DELETE CASCADE,
    person_id uuid PRIMARY KEY REFERENCES people(id) ON DELETE CASCADE,
    team_id text NOT NULL,
    slack_user_id text NOT NULL,
    code_hash bytea NOT NULL,
    expires_at timestamp with time zone NOT NULL,
    requested_at timestamp with time zone DEFAULT now() NOT NULL,
    CHECK (one)
);

CREATE TABLE slack_account_links (
    one boolean DEFAULT true NOT NULL REFERENCES slack_workspace_connections(one) ON DELETE CASCADE,
    person_id uuid PRIMARY KEY REFERENCES people(id) ON DELETE CASCADE,
    team_id text NOT NULL,
    slack_user_id text NOT NULL,
    notify boolean DEFAULT true NOT NULL,
    CHECK (one),
    UNIQUE (team_id, slack_user_id)
);

CREATE TABLE slack_comment_messages (
    comment_id bigint NOT NULL REFERENCES item_activity(id) ON DELETE CASCADE,
    one boolean DEFAULT true NOT NULL REFERENCES slack_workspace_connections(one) ON DELETE CASCADE,
    team_id text NOT NULL,
    channel_id text NOT NULL,
    message_ts text NOT NULL,
    thread_ts text NOT NULL,
    CHECK (one),
    PRIMARY KEY (comment_id, channel_id, message_ts)
);

CREATE TABLE slack_files (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    one boolean DEFAULT true NOT NULL REFERENCES slack_workspace_connections(one) ON DELETE CASCADE,
    item_id uuid NOT NULL REFERENCES work_items(id) ON DELETE CASCADE,
    comment_id bigint REFERENCES item_activity(id) ON DELETE CASCADE,
    actor uuid NOT NULL REFERENCES people(id) ON DELETE CASCADE,
    file_id text NOT NULL,
    attempts integer DEFAULT 0 NOT NULL,
    due_at timestamp with time zone DEFAULT now() NOT NULL,
    CHECK (file_id ~ '^F[A-Z0-9]{3,31}$'),
    CHECK (one)
);
CREATE INDEX slack_files_comment ON slack_files (comment_id) WHERE (comment_id IS NOT NULL);
CREATE INDEX slack_files_due ON slack_files (due_at, id);

CREATE TABLE slack_item_action_receipts (
    one boolean DEFAULT true NOT NULL REFERENCES slack_workspace_connections(one) ON DELETE CASCADE,
    team_id text NOT NULL,
    view_id text NOT NULL,
    received_at timestamp with time zone DEFAULT now() NOT NULL,
    CHECK (one),
    PRIMARY KEY (team_id, view_id)
);

CREATE TABLE slack_item_threads (
    one boolean DEFAULT true NOT NULL REFERENCES slack_workspace_connections(one) ON DELETE CASCADE,
    team_id text NOT NULL,
    channel_id text NOT NULL,
    thread_ts text NOT NULL,
    item_id uuid NOT NULL REFERENCES work_items(id) ON DELETE CASCADE,
    linked_by uuid REFERENCES people(id) ON DELETE SET NULL,
    linked_at timestamp with time zone DEFAULT now() NOT NULL,
    id uuid DEFAULT gen_random_uuid() NOT NULL UNIQUE,
    updates_by uuid REFERENCES people(id) ON DELETE SET NULL,
    CHECK (one),
    PRIMARY KEY (team_id, channel_id, thread_ts, item_id)
);
CREATE INDEX slack_item_threads_item ON slack_item_threads (item_id);

CREATE TABLE slack_sign_in_configs (
    one boolean DEFAULT true PRIMARY KEY REFERENCES slack_workspace_connections(one) ON DELETE CASCADE,
    config_id uuid DEFAULT gen_random_uuid() NOT NULL,
    team_id text NOT NULL,
    client_id text NOT NULL,
    encrypted_client_secret bytea NOT NULL,
    CHECK (one)
);

CREATE TABLE slack_sign_in_states (
    one boolean DEFAULT true NOT NULL REFERENCES slack_sign_in_configs(one) ON DELETE CASCADE,
    person_id uuid PRIMARY KEY REFERENCES people(id) ON DELETE CASCADE,
    config_id uuid NOT NULL,
    team_id text NOT NULL,
    state_hash bytea NOT NULL,
    nonce text NOT NULL,
    expires_at timestamp with time zone NOT NULL,
    expected_slack_user_id text DEFAULT '' NOT NULL,
    CHECK (one)
);

CREATE TABLE slack_thread_posts (
    thread_id uuid NOT NULL REFERENCES slack_item_threads(id) ON DELETE CASCADE,
    activity_id bigint NOT NULL REFERENCES item_activity(id) ON DELETE CASCADE,
    shared_by uuid REFERENCES people(id) ON DELETE CASCADE,
    due_at timestamp with time zone DEFAULT (now() + '00:00:20'::interval) NOT NULL,
    attempts integer DEFAULT 0 NOT NULL,
    sent_at timestamp with time zone,
    PRIMARY KEY (thread_id, activity_id)
);
CREATE INDEX slack_thread_posts_due ON slack_thread_posts (due_at) WHERE (sent_at IS NULL);

CREATE TABLE slack_item_messages (
    person_id uuid NOT NULL REFERENCES members(person_id) ON DELETE CASCADE,
    item_id uuid NOT NULL REFERENCES work_items(id) ON DELETE CASCADE,
    slack_user_id text NOT NULL,
    channel text NOT NULL,
    ts text NOT NULL,
    posted_at timestamp with time zone DEFAULT now() NOT NULL,
    activity_ids bigint[] DEFAULT '{}'::bigint[] NOT NULL,
    PRIMARY KEY (person_id, item_id)
);

-- migrate: down
DROP TABLE IF EXISTS slack_item_messages CASCADE;
DROP TABLE IF EXISTS slack_thread_posts CASCADE;
DROP TABLE IF EXISTS slack_sign_in_states CASCADE;
DROP TABLE IF EXISTS slack_sign_in_configs CASCADE;
DROP TABLE IF EXISTS slack_item_threads CASCADE;
DROP TABLE IF EXISTS slack_item_action_receipts CASCADE;
DROP TABLE IF EXISTS slack_files CASCADE;
DROP TABLE IF EXISTS slack_comment_messages CASCADE;
DROP TABLE IF EXISTS slack_account_links CASCADE;
DROP TABLE IF EXISTS slack_account_challenges CASCADE;
DROP TABLE IF EXISTS slack_workspace_connections CASCADE;
DROP TABLE IF EXISTS slack_pending_apps CASCADE;
DROP TABLE IF EXISTS slack_install_states CASCADE;
DROP TABLE IF EXISTS slack_app_configurations CASCADE;
