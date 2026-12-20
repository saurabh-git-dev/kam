-- description: The tables, functions and triggers of the Slack integration, as its migrations up to 0004 left them.
-- needs: core/0001_core_tables
-- migrate: up
-- Slack: the app, linked accounts, tracked threads and what kam posts.

CREATE FUNCTION slack_drop_deliveries() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 DELETE FROM chat_notifications WHERE person_id=OLD.person_id;
 RETURN OLD;
END $$;

CREATE FUNCTION slack_keep_notification_account() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 IF TG_OP<>'INSERT' THEN
  DELETE FROM notification_accounts WHERE person_id=OLD.person_id AND provider='slack';
 END IF;
 IF TG_OP<>'DELETE' AND NEW.notify THEN
  INSERT INTO notification_accounts(person_id,provider) VALUES (NEW.person_id,'slack') ON CONFLICT DO NOTHING;
 END IF;
 RETURN NULL;
END $$;

CREATE FUNCTION slack_queue_thread_post() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 INSERT INTO slack_thread_posts(thread_id,activity_id)
 SELECT t.id,NEW.id FROM slack_item_threads t
 WHERE t.item_id=NEW.item_id AND t.updates_by IS NOT NULL AND NEW.field IN ('state','assignee');
 RETURN NEW;
END $$;

CREATE TABLE slack_account_challenges (
    one boolean DEFAULT true NOT NULL,
    person_id uuid NOT NULL,
    team_id text NOT NULL,
    slack_user_id text NOT NULL,
    code_hash bytea NOT NULL,
    expires_at timestamp with time zone NOT NULL,
    requested_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT slack_account_challenges_one_check CHECK (one)
);

CREATE TABLE slack_account_links (
    one boolean DEFAULT true NOT NULL,
    person_id uuid NOT NULL,
    team_id text NOT NULL,
    slack_user_id text NOT NULL,
    notify boolean DEFAULT true NOT NULL,
    CONSTRAINT slack_account_links_one_check CHECK (one)
);

CREATE TABLE slack_app_configurations (
    one boolean DEFAULT true NOT NULL,
    encrypted_access_token bytea NOT NULL,
    encrypted_refresh_token bytea NOT NULL,
    expires_at timestamp with time zone NOT NULL,
    CONSTRAINT slack_app_configurations_one_check CHECK (one)
);

CREATE TABLE slack_app_names (
    one boolean DEFAULT true NOT NULL,
    name text NOT NULL,
    CONSTRAINT slack_app_names_one_check CHECK (one)
);

CREATE TABLE slack_comment_messages (
    comment_id bigint NOT NULL,
    one boolean DEFAULT true NOT NULL,
    team_id text NOT NULL,
    channel_id text NOT NULL,
    message_ts text NOT NULL,
    thread_ts text NOT NULL,
    CONSTRAINT slack_comment_messages_one_check CHECK (one)
);

CREATE TABLE slack_files (
    id bigint NOT NULL,
    one boolean DEFAULT true NOT NULL,
    item_id uuid NOT NULL,
    comment_id bigint,
    actor uuid NOT NULL,
    file_id text NOT NULL,
    attempts integer DEFAULT 0 NOT NULL,
    due_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT slack_files_file_id_check CHECK ((file_id ~ '^F[A-Z0-9]{3,31}$'::text)),
    CONSTRAINT slack_files_one_check CHECK (one)
);

ALTER TABLE slack_files ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME slack_files_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);

CREATE TABLE slack_install_states (
    person_id uuid NOT NULL,
    config_id uuid NOT NULL,
    state_hash bytea NOT NULL,
    expires_at timestamp with time zone NOT NULL
);

CREATE TABLE slack_item_action_receipts (
    one boolean DEFAULT true NOT NULL,
    team_id text NOT NULL,
    view_id text NOT NULL,
    received_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT slack_item_action_receipts_one_check CHECK (one)
);

CREATE TABLE slack_item_messages (
    person_id uuid NOT NULL,
    item_id uuid NOT NULL,
    slack_user_id text NOT NULL,
    channel text NOT NULL,
    ts text NOT NULL,
    posted_at timestamp with time zone DEFAULT now() NOT NULL,
    activity_ids bigint[] DEFAULT '{}'::bigint[] NOT NULL
);

CREATE TABLE slack_item_threads (
    one boolean DEFAULT true NOT NULL,
    team_id text NOT NULL,
    channel_id text NOT NULL,
    thread_ts text NOT NULL,
    item_id uuid NOT NULL,
    linked_by uuid,
    linked_at timestamp with time zone DEFAULT now() NOT NULL,
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    updates_by uuid,
    CONSTRAINT slack_item_threads_one_check CHECK (one)
);

CREATE TABLE slack_pending_apps (
    one boolean DEFAULT true NOT NULL,
    config_id uuid DEFAULT gen_random_uuid() NOT NULL,
    app_id text NOT NULL,
    client_id text NOT NULL,
    encrypted_client_secret bytea NOT NULL,
    encrypted_signing_secret bytea NOT NULL,
    CONSTRAINT slack_pending_apps_one_check CHECK (one)
);

CREATE TABLE slack_sign_in_configs (
    one boolean DEFAULT true NOT NULL,
    config_id uuid DEFAULT gen_random_uuid() NOT NULL,
    team_id text NOT NULL,
    client_id text NOT NULL,
    encrypted_client_secret bytea NOT NULL,
    CONSTRAINT slack_sign_in_configs_one_check CHECK (one)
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
    CONSTRAINT slack_sign_in_states_one_check CHECK (one)
);

CREATE TABLE slack_thread_posts (
    thread_id uuid NOT NULL,
    activity_id bigint NOT NULL,
    shared_by uuid,
    due_at timestamp with time zone DEFAULT (now() + '00:00:20'::interval) NOT NULL,
    attempts integer DEFAULT 0 NOT NULL,
    sent_at timestamp with time zone
);

CREATE TABLE slack_workspace_connections (
    one boolean DEFAULT true NOT NULL,
    team_id text NOT NULL,
    team_name text NOT NULL,
    bot_id text NOT NULL,
    encrypted_token bytea NOT NULL,
    verified_at timestamp with time zone DEFAULT now() NOT NULL,
    encrypted_signing_secret bytea,
    CONSTRAINT slack_workspace_connections_one_check CHECK (one)
);

ALTER TABLE ONLY slack_account_challenges
    ADD CONSTRAINT slack_account_challenges_pkey PRIMARY KEY (person_id);

ALTER TABLE ONLY slack_account_links
    ADD CONSTRAINT slack_account_links_pkey PRIMARY KEY (person_id);

ALTER TABLE ONLY slack_account_links
    ADD CONSTRAINT slack_account_links_team_id_slack_user_id_key UNIQUE (team_id, slack_user_id);

ALTER TABLE ONLY slack_app_configurations
    ADD CONSTRAINT slack_app_configurations_pkey PRIMARY KEY (one);

ALTER TABLE ONLY slack_app_names
    ADD CONSTRAINT slack_app_names_pkey PRIMARY KEY (one);

ALTER TABLE ONLY slack_comment_messages
    ADD CONSTRAINT slack_comment_messages_pkey PRIMARY KEY (comment_id, channel_id, message_ts);

ALTER TABLE ONLY slack_files
    ADD CONSTRAINT slack_files_pkey PRIMARY KEY (id);

ALTER TABLE ONLY slack_install_states
    ADD CONSTRAINT slack_install_states_pkey PRIMARY KEY (person_id);

ALTER TABLE ONLY slack_item_action_receipts
    ADD CONSTRAINT slack_item_action_receipts_pkey PRIMARY KEY (team_id, view_id);

ALTER TABLE ONLY slack_item_messages
    ADD CONSTRAINT slack_item_messages_pkey PRIMARY KEY (person_id, item_id);

ALTER TABLE ONLY slack_item_threads
    ADD CONSTRAINT slack_item_threads_id_key UNIQUE (id);

ALTER TABLE ONLY slack_item_threads
    ADD CONSTRAINT slack_item_threads_pkey PRIMARY KEY (team_id, channel_id, thread_ts, item_id);

ALTER TABLE ONLY slack_pending_apps
    ADD CONSTRAINT slack_pending_apps_pkey PRIMARY KEY (one);

ALTER TABLE ONLY slack_sign_in_configs
    ADD CONSTRAINT slack_sign_in_configs_pkey PRIMARY KEY (one);

ALTER TABLE ONLY slack_sign_in_states
    ADD CONSTRAINT slack_sign_in_states_pkey PRIMARY KEY (person_id);

ALTER TABLE ONLY slack_thread_posts
    ADD CONSTRAINT slack_thread_posts_pkey PRIMARY KEY (thread_id, activity_id);

ALTER TABLE ONLY slack_workspace_connections
    ADD CONSTRAINT slack_workspace_connections_pkey PRIMARY KEY (one);

CREATE INDEX slack_files_comment ON slack_files USING btree (comment_id) WHERE (comment_id IS NOT NULL);

CREATE INDEX slack_files_due ON slack_files USING btree (due_at, id);

CREATE INDEX slack_item_threads_item ON slack_item_threads USING btree (item_id);

CREATE INDEX slack_thread_posts_due ON slack_thread_posts USING btree (due_at) WHERE (sent_at IS NULL);

CREATE TRIGGER slack_announce_delete AFTER DELETE ON slack_item_threads REFERENCING OLD TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();

CREATE TRIGGER slack_announce_insert AFTER INSERT ON slack_item_threads REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();

CREATE TRIGGER slack_announce_update AFTER UPDATE ON slack_item_threads REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();

CREATE TRIGGER slack_drop_deliveries AFTER DELETE ON slack_account_links FOR EACH ROW EXECUTE FUNCTION slack_drop_deliveries();

CREATE TRIGGER slack_keep_notification_account AFTER INSERT OR DELETE OR UPDATE OF notify, person_id ON slack_account_links FOR EACH ROW EXECUTE FUNCTION slack_keep_notification_account();

CREATE TRIGGER slack_queue_thread_post AFTER INSERT ON item_activities FOR EACH ROW WHEN ((new.via <> 'import'::text)) EXECUTE FUNCTION slack_queue_thread_post();

ALTER TABLE ONLY slack_account_challenges
    ADD CONSTRAINT slack_account_challenges_one_fkey FOREIGN KEY (one) REFERENCES slack_workspace_connections(one) ON DELETE CASCADE;

ALTER TABLE ONLY slack_account_challenges
    ADD CONSTRAINT slack_account_challenges_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE;

ALTER TABLE ONLY slack_account_links
    ADD CONSTRAINT slack_account_links_one_fkey FOREIGN KEY (one) REFERENCES slack_workspace_connections(one) ON DELETE CASCADE;

ALTER TABLE ONLY slack_account_links
    ADD CONSTRAINT slack_account_links_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE;

ALTER TABLE ONLY slack_comment_messages
    ADD CONSTRAINT slack_comment_messages_comment_id_fkey FOREIGN KEY (comment_id) REFERENCES item_comments(id) ON DELETE CASCADE;

ALTER TABLE ONLY slack_comment_messages
    ADD CONSTRAINT slack_comment_messages_one_fkey FOREIGN KEY (one) REFERENCES slack_workspace_connections(one) ON DELETE CASCADE;

ALTER TABLE ONLY slack_files
    ADD CONSTRAINT slack_files_actor_fkey FOREIGN KEY (actor) REFERENCES people(id) ON DELETE CASCADE;

ALTER TABLE ONLY slack_files
    ADD CONSTRAINT slack_files_comment_id_fkey FOREIGN KEY (comment_id) REFERENCES item_comments(id) ON DELETE CASCADE;

ALTER TABLE ONLY slack_files
    ADD CONSTRAINT slack_files_item_id_fkey FOREIGN KEY (item_id) REFERENCES work_items(id) ON DELETE CASCADE;

ALTER TABLE ONLY slack_files
    ADD CONSTRAINT slack_files_one_fkey FOREIGN KEY (one) REFERENCES slack_workspace_connections(one) ON DELETE CASCADE;

ALTER TABLE ONLY slack_install_states
    ADD CONSTRAINT slack_install_states_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE;

ALTER TABLE ONLY slack_item_action_receipts
    ADD CONSTRAINT slack_item_action_receipts_one_fkey FOREIGN KEY (one) REFERENCES slack_workspace_connections(one) ON DELETE CASCADE;

ALTER TABLE ONLY slack_item_messages
    ADD CONSTRAINT slack_item_messages_item_id_fkey FOREIGN KEY (item_id) REFERENCES work_items(id) ON DELETE CASCADE;

ALTER TABLE ONLY slack_item_messages
    ADD CONSTRAINT slack_item_messages_person_id_fkey FOREIGN KEY (person_id) REFERENCES members(person_id) ON DELETE CASCADE;

ALTER TABLE ONLY slack_item_threads
    ADD CONSTRAINT slack_item_threads_item_id_fkey FOREIGN KEY (item_id) REFERENCES work_items(id) ON DELETE CASCADE;

ALTER TABLE ONLY slack_item_threads
    ADD CONSTRAINT slack_item_threads_linked_by_fkey FOREIGN KEY (linked_by) REFERENCES people(id) ON DELETE SET NULL;

ALTER TABLE ONLY slack_item_threads
    ADD CONSTRAINT slack_item_threads_one_fkey FOREIGN KEY (one) REFERENCES slack_workspace_connections(one) ON DELETE CASCADE;

ALTER TABLE ONLY slack_item_threads
    ADD CONSTRAINT slack_item_threads_updates_by_fkey FOREIGN KEY (updates_by) REFERENCES people(id) ON DELETE SET NULL;

ALTER TABLE ONLY slack_sign_in_configs
    ADD CONSTRAINT slack_sign_in_configs_one_fkey FOREIGN KEY (one) REFERENCES slack_workspace_connections(one) ON DELETE CASCADE;

ALTER TABLE ONLY slack_sign_in_states
    ADD CONSTRAINT slack_sign_in_states_one_fkey FOREIGN KEY (one) REFERENCES slack_sign_in_configs(one) ON DELETE CASCADE;

ALTER TABLE ONLY slack_sign_in_states
    ADD CONSTRAINT slack_sign_in_states_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE;

ALTER TABLE ONLY slack_thread_posts
    ADD CONSTRAINT slack_thread_posts_activity_id_fkey FOREIGN KEY (activity_id) REFERENCES item_activities(id) ON DELETE CASCADE;

ALTER TABLE ONLY slack_thread_posts
    ADD CONSTRAINT slack_thread_posts_shared_by_fkey FOREIGN KEY (shared_by) REFERENCES people(id) ON DELETE CASCADE;

ALTER TABLE ONLY slack_thread_posts
    ADD CONSTRAINT slack_thread_posts_thread_id_fkey FOREIGN KEY (thread_id) REFERENCES slack_item_threads(id) ON DELETE CASCADE;

-- migrate: down
DROP TRIGGER slack_queue_thread_post ON item_activities;
DROP TABLE slack_account_challenges,
 slack_account_links,
 slack_app_configurations,
 slack_app_names,
 slack_comment_messages,
 slack_files,
 slack_install_states,
 slack_item_action_receipts,
 slack_item_messages,
 slack_item_threads,
 slack_pending_apps,
 slack_sign_in_configs,
 slack_sign_in_states,
 slack_thread_posts,
 slack_workspace_connections;
DROP FUNCTION slack_drop_deliveries(),
 slack_keep_notification_account(),
 slack_queue_thread_post();
