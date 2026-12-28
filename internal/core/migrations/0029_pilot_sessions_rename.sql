-- description: Pilot's chats become sessions, from any place
-- migrate: up
ALTER TABLE pilot_chats RENAME TO pilot_sessions;
ALTER TABLE pilot_sessions RENAME COLUMN category TO surface;
ALTER TABLE pilot_sessions RENAME CONSTRAINT pilot_chats_category_check TO pilot_sessions_surface_check;
ALTER TABLE pilot_sessions RENAME CONSTRAINT pilot_chats_title_check TO pilot_sessions_title_check;
ALTER TABLE pilot_sessions RENAME CONSTRAINT pilot_chats_pkey TO pilot_sessions_pkey;
ALTER TABLE pilot_sessions RENAME CONSTRAINT pilot_chats_item_id_fkey TO pilot_sessions_item_id_fkey;
ALTER TABLE pilot_sessions RENAME CONSTRAINT pilot_chats_model_id_fkey TO pilot_sessions_model_id_fkey;
ALTER TABLE pilot_sessions RENAME CONSTRAINT pilot_chats_page_id_fkey TO pilot_sessions_page_id_fkey;
ALTER TABLE pilot_sessions RENAME CONSTRAINT pilot_chats_person_id_fkey TO pilot_sessions_person_id_fkey;
ALTER INDEX pilot_chats_owner RENAME TO pilot_sessions_owner;
ALTER INDEX pilot_chats_used RENAME TO pilot_sessions_used;
ALTER INDEX pilot_chats_archived RENAME TO pilot_sessions_archived;
ALTER INDEX pilot_chats_item RENAME TO pilot_sessions_item;

ALTER TABLE pilot_chat_files RENAME TO pilot_session_files;
ALTER TABLE pilot_session_files RENAME COLUMN chat_id TO session_id;
ALTER TABLE pilot_session_files RENAME CONSTRAINT pilot_chat_files_pkey TO pilot_session_files_pkey;
ALTER TABLE pilot_session_files RENAME CONSTRAINT pilot_chat_files_chat_id_fkey TO pilot_session_files_session_id_fkey;
ALTER TABLE pilot_session_files RENAME CONSTRAINT pilot_chat_files_id_fkey TO pilot_session_files_id_fkey;
ALTER INDEX pilot_chat_files_file RENAME TO pilot_session_files_file;

ALTER TABLE pilot_chat_projects RENAME TO pilot_session_projects;
ALTER TABLE pilot_session_projects RENAME COLUMN chat_id TO session_id;
ALTER TABLE pilot_session_projects RENAME CONSTRAINT pilot_chat_projects_pkey TO pilot_session_projects_pkey;
ALTER TABLE pilot_session_projects RENAME CONSTRAINT pilot_chat_projects_chat_id_fkey TO pilot_session_projects_session_id_fkey;

ALTER TABLE pilot_requests RENAME COLUMN chat_id TO session_id;
ALTER TABLE pilot_requests RENAME CONSTRAINT pilot_requests_chat_id_fkey TO pilot_requests_session_id_fkey;
ALTER TABLE pilot_messages RENAME COLUMN chat_id TO session_id;
ALTER TABLE pilot_messages RENAME CONSTRAINT pilot_messages_chat_id_fkey TO pilot_messages_session_id_fkey;
ALTER INDEX pilot_messages_chat RENAME TO pilot_messages_session;
ALTER TABLE pilot_suggestions RENAME COLUMN chat_id TO session_id;
ALTER TABLE pilot_suggestions RENAME CONSTRAINT pilot_suggestions_chat_id_fkey TO pilot_suggestions_session_id_fkey;
ALTER INDEX pilot_suggestions_chat RENAME TO pilot_suggestions_session;
ALTER TABLE pilot_replies RENAME COLUMN chat_id TO session_id;
ALTER TABLE pilot_replies RENAME CONSTRAINT pilot_replies_chat_id_fkey TO pilot_replies_session_id_fkey;
ALTER INDEX pilot_replies_chat RENAME TO pilot_replies_session;
-- area: reminders
ALTER TABLE reminders RENAME COLUMN chat_id TO session_id;
ALTER TABLE reminders RENAME CONSTRAINT reminders_chat_id_fkey TO reminders_session_id_fkey;

CREATE OR REPLACE FUNCTION file_linked(file uuid) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT EXISTS(SELECT 1 FROM item_attachments WHERE id=file) OR EXISTS(SELECT 1 FROM wiki_files WHERE id=file)
  OR EXISTS(SELECT 1 FROM pilot_session_files WHERE id=file) OR EXISTS(SELECT 1 FROM item_text_version_files WHERE file_id=file)
$$;
CREATE OR REPLACE FUNCTION file_usable(person uuid, file uuid) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT EXISTS(SELECT 1 FROM files f WHERE f.id=file AND f.uploaded_by=person AND NOT file_linked(f.id))
  OR EXISTS(SELECT 1 FROM item_attachments a JOIN work_items w ON w.id=a.item_id
   WHERE a.id=file AND a.deleted_at IS NULL AND (NOT a.draft OR a.uploaded_by=person) AND project_can(w.project_id,person,'project.read'))
  OR EXISTS(SELECT 1 FROM wiki_files x WHERE x.id=file AND (x.page_id IS NULL AND x.uploaded_by=person
   OR can(person,'wiki.read') AND EXISTS(SELECT 1 FROM wiki_pages w WHERE w.id=x.page_id AND w.deleted_at IS NULL AND (w.private_to IS NULL OR w.private_to=person))))
  OR EXISTS(SELECT 1 FROM pilot_session_files x JOIN pilot_sessions c ON c.id=x.session_id WHERE x.id=file AND c.person_id=person)
$$;

UPDATE schema_history SET down=regexp_replace(regexp_replace(regexp_replace(down,
 '\mpilot_chats\M','pilot_sessions','g'),'\mpilot_chat_files\M','pilot_session_files','g'),'\mpilot_chat_projects\M','pilot_session_projects','g');
UPDATE schema_detached SET on_table='pilot_sessions' WHERE on_table='pilot_chats';
UPDATE schema_detached SET definition=regexp_replace(definition,'\mpilot_chats\M','pilot_sessions','g');
-- migrate: down
UPDATE schema_history SET down=regexp_replace(regexp_replace(regexp_replace(down,
 '\mpilot_sessions\M','pilot_chats','g'),'\mpilot_session_files\M','pilot_chat_files','g'),'\mpilot_session_projects\M','pilot_chat_projects','g');
UPDATE schema_detached SET on_table='pilot_chats' WHERE on_table='pilot_sessions';
UPDATE schema_detached SET definition=regexp_replace(definition,'\mpilot_sessions\M','pilot_chats','g');

ALTER TABLE reminders RENAME CONSTRAINT reminders_session_id_fkey TO reminders_chat_id_fkey;
ALTER TABLE reminders RENAME COLUMN session_id TO chat_id;
ALTER INDEX pilot_replies_session RENAME TO pilot_replies_chat;
ALTER TABLE pilot_replies RENAME CONSTRAINT pilot_replies_session_id_fkey TO pilot_replies_chat_id_fkey;
ALTER TABLE pilot_replies RENAME COLUMN session_id TO chat_id;
ALTER INDEX pilot_suggestions_session RENAME TO pilot_suggestions_chat;
ALTER TABLE pilot_suggestions RENAME CONSTRAINT pilot_suggestions_session_id_fkey TO pilot_suggestions_chat_id_fkey;
ALTER TABLE pilot_suggestions RENAME COLUMN session_id TO chat_id;
ALTER INDEX pilot_messages_session RENAME TO pilot_messages_chat;
ALTER TABLE pilot_messages RENAME CONSTRAINT pilot_messages_session_id_fkey TO pilot_messages_chat_id_fkey;
ALTER TABLE pilot_messages RENAME COLUMN session_id TO chat_id;
ALTER TABLE pilot_requests RENAME CONSTRAINT pilot_requests_session_id_fkey TO pilot_requests_chat_id_fkey;
ALTER TABLE pilot_requests RENAME COLUMN session_id TO chat_id;

ALTER TABLE pilot_session_projects RENAME CONSTRAINT pilot_session_projects_session_id_fkey TO pilot_chat_projects_chat_id_fkey;
ALTER TABLE pilot_session_projects RENAME CONSTRAINT pilot_session_projects_pkey TO pilot_chat_projects_pkey;
ALTER TABLE pilot_session_projects RENAME COLUMN session_id TO chat_id;
ALTER TABLE pilot_session_projects RENAME TO pilot_chat_projects;

ALTER INDEX pilot_session_files_file RENAME TO pilot_chat_files_file;
ALTER TABLE pilot_session_files RENAME CONSTRAINT pilot_session_files_id_fkey TO pilot_chat_files_id_fkey;
ALTER TABLE pilot_session_files RENAME CONSTRAINT pilot_session_files_session_id_fkey TO pilot_chat_files_chat_id_fkey;
ALTER TABLE pilot_session_files RENAME CONSTRAINT pilot_session_files_pkey TO pilot_chat_files_pkey;
ALTER TABLE pilot_session_files RENAME COLUMN session_id TO chat_id;
ALTER TABLE pilot_session_files RENAME TO pilot_chat_files;

ALTER INDEX pilot_sessions_item RENAME TO pilot_chats_item;
ALTER INDEX pilot_sessions_archived RENAME TO pilot_chats_archived;
ALTER INDEX pilot_sessions_used RENAME TO pilot_chats_used;
ALTER INDEX pilot_sessions_owner RENAME TO pilot_chats_owner;
ALTER TABLE pilot_sessions RENAME CONSTRAINT pilot_sessions_person_id_fkey TO pilot_chats_person_id_fkey;
ALTER TABLE pilot_sessions RENAME CONSTRAINT pilot_sessions_page_id_fkey TO pilot_chats_page_id_fkey;
ALTER TABLE pilot_sessions RENAME CONSTRAINT pilot_sessions_model_id_fkey TO pilot_chats_model_id_fkey;
ALTER TABLE pilot_sessions RENAME CONSTRAINT pilot_sessions_item_id_fkey TO pilot_chats_item_id_fkey;
ALTER TABLE pilot_sessions RENAME CONSTRAINT pilot_sessions_pkey TO pilot_chats_pkey;
ALTER TABLE pilot_sessions RENAME CONSTRAINT pilot_sessions_title_check TO pilot_chats_title_check;
ALTER TABLE pilot_sessions RENAME CONSTRAINT pilot_sessions_surface_check TO pilot_chats_category_check;
ALTER TABLE pilot_sessions RENAME COLUMN surface TO category;
ALTER TABLE pilot_sessions RENAME TO pilot_chats;

CREATE OR REPLACE FUNCTION file_linked(file uuid) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT EXISTS(SELECT 1 FROM item_attachments WHERE id=file) OR EXISTS(SELECT 1 FROM wiki_files WHERE id=file)
  OR EXISTS(SELECT 1 FROM pilot_chat_files WHERE id=file) OR EXISTS(SELECT 1 FROM item_text_version_files WHERE file_id=file)
$$;
CREATE OR REPLACE FUNCTION file_usable(person uuid, file uuid) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT EXISTS(SELECT 1 FROM files f WHERE f.id=file AND f.uploaded_by=person AND NOT file_linked(f.id))
  OR EXISTS(SELECT 1 FROM item_attachments a JOIN work_items w ON w.id=a.item_id
   WHERE a.id=file AND a.deleted_at IS NULL AND (NOT a.draft OR a.uploaded_by=person) AND project_can(w.project_id,person,'project.read'))
  OR EXISTS(SELECT 1 FROM wiki_files x WHERE x.id=file AND (x.page_id IS NULL AND x.uploaded_by=person
   OR can(person,'wiki.read') AND EXISTS(SELECT 1 FROM wiki_pages w WHERE w.id=x.page_id AND w.deleted_at IS NULL AND (w.private_to IS NULL OR w.private_to=person))))
  OR EXISTS(SELECT 1 FROM pilot_chat_files x JOIN pilot_chats c ON c.id=x.chat_id WHERE x.id=file AND c.person_id=person)
$$;
