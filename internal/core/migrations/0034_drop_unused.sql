-- description: Drop the functions nothing calls, the indexes a primary key covers, and the columns nothing reads
-- migrate: up
DROP FUNCTION project_changed(), item_changed(), host_on(text);
DROP INDEX pilot_chat_files_chat, item_attachments_item;
ALTER TABLE sign_in_providers DROP COLUMN changed_at;
ALTER TABLE oauth_apps DROP COLUMN created_by;
ALTER TABLE item_attachments DROP COLUMN deleted_by;
ALTER TABLE seen_changes DROP COLUMN place;
ALTER TABLE item_former_keys DROP COLUMN moved_at;
ALTER TABLE missing_files DROP COLUMN found_at;
ALTER TABLE item_reminders DROP COLUMN sent_at;
ALTER TABLE wiki_drafts DROP COLUMN started_at;
ALTER TABLE wiki_draft_steps DROP COLUMN author, DROP COLUMN at;
ALTER TABLE notification_queue DROP COLUMN queued_at;
ALTER TABLE pilot_chat_files DROP COLUMN created_at;
ALTER TABLE item_code_links DROP COLUMN changed_by;
ALTER TABLE project_repositories DROP COLUMN added_by;
ALTER TABLE imported_items DROP COLUMN source_url, DROP COLUMN import_id;

-- migrate: down
-- What the columns held is gone: they come back with their defaults, or empty.
ALTER TABLE imported_items ADD COLUMN source_url text DEFAULT ''::text NOT NULL,
    ADD COLUMN import_id uuid CONSTRAINT imported_items_import_id_fkey REFERENCES item_imports(id) ON DELETE SET NULL;
ALTER TABLE project_repositories ADD COLUMN added_by uuid CONSTRAINT project_repositories_added_by_fkey REFERENCES people(id) ON DELETE SET NULL;
ALTER TABLE item_code_links ADD COLUMN changed_by uuid CONSTRAINT item_code_links_changed_by_fkey1 REFERENCES people(id) ON DELETE SET NULL;
ALTER TABLE pilot_chat_files ADD COLUMN created_at timestamp with time zone DEFAULT now() NOT NULL;
ALTER TABLE notification_queue ADD COLUMN queued_at timestamp with time zone DEFAULT now() NOT NULL;
ALTER TABLE wiki_draft_steps ADD COLUMN author uuid CONSTRAINT wiki_draft_steps_author_fkey REFERENCES people(id),
    ADD COLUMN at timestamp with time zone DEFAULT now() NOT NULL;
ALTER TABLE wiki_drafts ADD COLUMN started_at timestamp with time zone DEFAULT now() NOT NULL;
ALTER TABLE item_reminders ADD COLUMN sent_at timestamp with time zone DEFAULT now() NOT NULL;
ALTER TABLE missing_files ADD COLUMN found_at timestamp with time zone DEFAULT now() NOT NULL;
ALTER TABLE item_former_keys ADD COLUMN moved_at timestamp with time zone DEFAULT now() NOT NULL;
ALTER TABLE seen_changes ADD COLUMN place text DEFAULT 'item'::text NOT NULL
    CONSTRAINT seen_changes_place_check CHECK ((place = ANY (ARRAY['item'::text, 'read'::text])));
ALTER TABLE seen_changes ALTER COLUMN place DROP DEFAULT;
ALTER TABLE item_attachments ADD COLUMN deleted_by uuid CONSTRAINT item_attachments_deleted_by_fkey REFERENCES people(id) ON DELETE SET NULL;
ALTER TABLE oauth_apps ADD COLUMN created_by text DEFAULT ''::text NOT NULL;
ALTER TABLE sign_in_providers ADD COLUMN changed_at timestamp with time zone DEFAULT now() NOT NULL;
CREATE INDEX item_attachments_item ON item_attachments (item_id);
CREATE INDEX pilot_chat_files_chat ON pilot_chat_files (chat_id);

CREATE FUNCTION project_changed() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 PERFORM announce_project(CASE WHEN TG_OP='DELETE' THEN OLD.project_id ELSE NEW.project_id END);
 RETURN NULL;
END $$;

CREATE FUNCTION item_changed() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 PERFORM announce_project((SELECT w.project_id FROM work_items w WHERE w.id=CASE WHEN TG_OP='DELETE' THEN OLD.item_id ELSE NEW.item_id END));
 RETURN NULL;
END $$;

CREATE FUNCTION host_on(which text) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT EXISTS(SELECT 1 FROM code_hosts h WHERE h.id::text=which
  AND (NOT h.app OR EXISTS(SELECT 1 FROM code_host_sites s WHERE s.kind=h.kind AND s.installation_id IS NOT NULL)))
$$;
