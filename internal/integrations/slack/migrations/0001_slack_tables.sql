-- description: The tables of Slack: the connection, accounts, tracked threads, files and messages
-- needs: core/0024_webhooks_functions
-- migrate: up
-- Slack: the app, linked accounts, tracked threads and what kam posts.

CREATE TABLE slack_app_configurations (
    one boolean DEFAULT true NOT NULL,
    sealed_access_token bytea NOT NULL,
    sealed_refresh_token bytea NOT NULL,
    expires_at timestamp with time zone NOT NULL,
    CONSTRAINT slack_app_configurations_one_check CHECK (one),
    CONSTRAINT slack_app_configurations_pkey PRIMARY KEY (one)
);

CREATE TABLE slack_app_names (
    one boolean DEFAULT true NOT NULL,
    name text NOT NULL,
    command text,
    applied_command text,
    icon bytea,
    CONSTRAINT slack_app_names_one_check CHECK (one),
    CONSTRAINT slack_app_names_pkey PRIMARY KEY (one)
);

CREATE TABLE slack_install_states (
    person_id uuid NOT NULL,
    config_id uuid NOT NULL,
    state_hash bytea NOT NULL,
    expires_at timestamp with time zone NOT NULL,
    CONSTRAINT slack_install_states_pkey PRIMARY KEY (person_id),
    CONSTRAINT slack_install_states_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE
);

CREATE TABLE slack_item_messages (
    person_id uuid NOT NULL,
    item_id uuid NOT NULL,
    slack_user_id text NOT NULL,
    channel text NOT NULL,
    ts text NOT NULL,
    posted_at timestamp with time zone DEFAULT now() NOT NULL,
    activity_ids bigint[] DEFAULT '{}'::bigint[] NOT NULL,
    CONSTRAINT slack_item_messages_pkey PRIMARY KEY (person_id, item_id),
    CONSTRAINT slack_item_messages_item_id_fkey FOREIGN KEY (item_id) REFERENCES work_items(id) ON DELETE CASCADE,
    CONSTRAINT slack_item_messages_person_id_fkey FOREIGN KEY (person_id) REFERENCES person_roles(person_id) ON DELETE CASCADE
);

CREATE TABLE slack_pending_apps (
    one boolean DEFAULT true NOT NULL,
    config_id uuid DEFAULT gen_random_uuid() NOT NULL,
    app_id text NOT NULL,
    client_id text NOT NULL,
    sealed_client_secret bytea NOT NULL,
    sealed_signing_secret bytea NOT NULL,
    team_id text,
    team_name text,
    bot_id text,
    sealed_token bytea,
    CONSTRAINT slack_pending_apps_one_check CHECK (one),
    CONSTRAINT slack_pending_apps_pkey PRIMARY KEY (one)
);

CREATE TABLE slack_workspace_connections (
    one boolean DEFAULT true NOT NULL,
    team_id text NOT NULL,
    team_name text NOT NULL,
    bot_id text NOT NULL,
    sealed_token bytea,
    verified_at timestamp with time zone DEFAULT now() NOT NULL,
    sealed_signing_secret bytea,
    disconnected_at timestamp with time zone,
    CONSTRAINT slack_workspace_connections_one_check CHECK (one),
    CONSTRAINT slack_workspace_connections_pkey PRIMARY KEY (one),
    CONSTRAINT slack_workspace_connections_token_check CHECK (((sealed_token IS NULL) = (disconnected_at IS NOT NULL)))
);

CREATE TABLE slack_account_challenges (
    one boolean DEFAULT true NOT NULL,
    person_id uuid NOT NULL,
    team_id text NOT NULL,
    slack_user_id text NOT NULL,
    code_hash bytea NOT NULL,
    expires_at timestamp with time zone NOT NULL,
    requested_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT slack_account_challenges_one_check CHECK (one),
    CONSTRAINT slack_account_challenges_pkey PRIMARY KEY (person_id),
    CONSTRAINT slack_account_challenges_one_fkey FOREIGN KEY (one) REFERENCES slack_workspace_connections(one) ON DELETE CASCADE,
    CONSTRAINT slack_account_challenges_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE
);

CREATE TABLE slack_account_links (
    one boolean DEFAULT true NOT NULL,
    person_id uuid NOT NULL,
    team_id text NOT NULL,
    slack_user_id text NOT NULL,
    notify boolean DEFAULT true NOT NULL,
    CONSTRAINT slack_account_links_one_check CHECK (one),
    CONSTRAINT slack_account_links_pkey PRIMARY KEY (person_id),
    CONSTRAINT slack_account_links_team_id_slack_user_id_key UNIQUE (team_id, slack_user_id),
    CONSTRAINT slack_account_links_one_fkey FOREIGN KEY (one) REFERENCES slack_workspace_connections(one) ON DELETE CASCADE,
    CONSTRAINT slack_account_links_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE
);

CREATE TABLE slack_comment_messages (
    comment_id bigint NOT NULL,
    one boolean DEFAULT true NOT NULL,
    team_id text NOT NULL,
    channel_id text NOT NULL,
    message_ts text NOT NULL,
    thread_ts text NOT NULL,
    CONSTRAINT slack_comment_messages_one_check CHECK (one),
    CONSTRAINT slack_comment_messages_pkey PRIMARY KEY (comment_id, channel_id, message_ts),
    CONSTRAINT slack_comment_messages_comment_id_fkey FOREIGN KEY (comment_id) REFERENCES item_comments(id) ON DELETE CASCADE,
    CONSTRAINT slack_comment_messages_one_fkey FOREIGN KEY (one) REFERENCES slack_workspace_connections(one) ON DELETE CASCADE
);

CREATE TABLE slack_files (
    id bigint GENERATED ALWAYS AS IDENTITY NOT NULL,
    one boolean DEFAULT true NOT NULL,
    item_id uuid NOT NULL,
    comment_id bigint,
    actor_id uuid NOT NULL,
    file_id text NOT NULL,
    attempts integer DEFAULT 0 NOT NULL,
    due_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT slack_files_file_id_check CHECK ((file_id ~ '^F[A-Z0-9]{3,31}$'::text)),
    CONSTRAINT slack_files_one_check CHECK (one),
    CONSTRAINT slack_files_pkey PRIMARY KEY (id),
    CONSTRAINT slack_files_actor_id_fkey FOREIGN KEY (actor_id) REFERENCES people(id) ON DELETE CASCADE,
    CONSTRAINT slack_files_comment_id_fkey FOREIGN KEY (comment_id) REFERENCES item_comments(id) ON DELETE CASCADE,
    CONSTRAINT slack_files_item_id_fkey FOREIGN KEY (item_id) REFERENCES work_items(id) ON DELETE CASCADE,
    CONSTRAINT slack_files_one_fkey FOREIGN KEY (one) REFERENCES slack_workspace_connections(one) ON DELETE CASCADE
);
CREATE INDEX slack_files_comment ON slack_files (comment_id) WHERE (comment_id IS NOT NULL);
CREATE INDEX slack_files_due ON slack_files (due_at, id);

CREATE TABLE slack_item_action_receipts (
    one boolean DEFAULT true NOT NULL,
    team_id text NOT NULL,
    view_id text NOT NULL,
    CONSTRAINT slack_item_action_receipts_one_check CHECK (one),
    CONSTRAINT slack_item_action_receipts_pkey PRIMARY KEY (team_id, view_id),
    CONSTRAINT slack_item_action_receipts_one_fkey FOREIGN KEY (one) REFERENCES slack_workspace_connections(one) ON DELETE CASCADE
);

CREATE TABLE slack_sign_in_configs (
    one boolean DEFAULT true NOT NULL,
    config_id uuid DEFAULT gen_random_uuid() NOT NULL,
    team_id text NOT NULL,
    client_id text NOT NULL,
    sealed_client_secret bytea NOT NULL,
    CONSTRAINT slack_sign_in_configs_one_check CHECK (one),
    CONSTRAINT slack_sign_in_configs_pkey PRIMARY KEY (one),
    CONSTRAINT slack_sign_in_configs_one_fkey FOREIGN KEY (one) REFERENCES slack_workspace_connections(one) ON DELETE CASCADE
);

CREATE TABLE slack_sign_in_states (
    one boolean DEFAULT true NOT NULL,
    person_id uuid NOT NULL,
    config_id uuid NOT NULL,
    team_id text NOT NULL,
    state_hash bytea NOT NULL,
    nonce text NOT NULL,
    expires_at timestamp with time zone NOT NULL,
    expected_slack_user_id text DEFAULT ''::text NOT NULL,
    CONSTRAINT slack_sign_in_states_one_check CHECK (one),
    CONSTRAINT slack_sign_in_states_pkey PRIMARY KEY (person_id),
    CONSTRAINT slack_sign_in_states_one_fkey FOREIGN KEY (one) REFERENCES slack_sign_in_configs(one) ON DELETE CASCADE,
    CONSTRAINT slack_sign_in_states_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE
);

-- migrate: down
DROP TABLE slack_sign_in_states,
 slack_sign_in_configs,
 slack_item_action_receipts,
 slack_files,
 slack_comment_messages,
 slack_account_links,
 slack_account_challenges,
 slack_workspace_connections,
 slack_pending_apps,
 slack_item_messages,
 slack_install_states,
 slack_app_names,
 slack_app_configurations;
