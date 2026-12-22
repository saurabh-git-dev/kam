-- description: Every table of Pilot's starts with pilot_, as its newer ones do
-- migrate: up
ALTER TABLE ai_chats RENAME TO pilot_chats;
ALTER TABLE ai_chat_files RENAME TO pilot_chat_files;
ALTER TABLE ai_chat_projects RENAME TO pilot_chat_projects;
ALTER TABLE ai_messages RENAME TO pilot_messages;
ALTER TABLE ai_project_settings RENAME TO pilot_project_settings;
ALTER TABLE ai_providers RENAME TO pilot_providers;
ALTER TABLE ai_ratings RENAME TO pilot_ratings;
ALTER TABLE ai_replies RENAME TO pilot_replies;
ALTER TABLE ai_settings RENAME TO pilot_settings;
ALTER TABLE ai_suggestions RENAME TO pilot_suggestions;
ALTER TABLE ai_summaries RENAME TO pilot_summaries;
ALTER TABLE ai_usage RENAME TO pilot_usage;

-- Their constraints, indexes and identity sequences follow, under the names a fresh install gives them.
DO $$
DECLARE t text; r record;
BEGIN
 FOREACH t IN ARRAY ARRAY['chats','chat_files','chat_projects','messages','project_settings','providers','ratings',
  'replies','settings','suggestions','summaries','usage'] LOOP
  FOR r IN SELECT conname AS name FROM pg_constraint WHERE conrelid=('pilot_'||t)::regclass AND conname LIKE 'ai\_%' LOOP
   EXECUTE format('ALTER TABLE %I RENAME CONSTRAINT %I TO %I', 'pilot_'||t, r.name, 'pilot_'||substr(r.name,4));
  END LOOP;
  FOR r IN SELECT i.relname AS name FROM pg_index x JOIN pg_class i ON i.oid=x.indexrelid
   WHERE x.indrelid=('pilot_'||t)::regclass AND i.relname LIKE 'ai\_%' LOOP
   EXECUTE format('ALTER INDEX %I RENAME TO %I', r.name, 'pilot_'||substr(r.name,4));
  END LOOP;
  FOR r IN SELECT s.relname AS name FROM pg_depend d JOIN pg_class s ON s.oid=d.objid
   WHERE d.refobjid=('pilot_'||t)::regclass AND s.relkind='S' AND s.relname LIKE 'ai\_%' LOOP
   EXECUTE format('ALTER SEQUENCE %I RENAME TO %I', r.name, 'pilot_'||substr(r.name,4));
  END LOOP;
 END LOOP;
END $$;

ALTER FUNCTION ai_on(uuid) RENAME TO pilot_on;

CREATE OR REPLACE FUNCTION pilot_on(project uuid) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT EXISTS(SELECT 1 FROM projects p JOIN pilot_settings a ON a.enabled AND EXISTS(SELECT 1 FROM pilot_providers v WHERE v.enabled)
  LEFT JOIN pilot_project_settings s ON s.project_id=p.id WHERE p.id=project AND coalesce(s.mode,'propose')<>'off')
$$;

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

-- migrate: down
CREATE OR REPLACE FUNCTION file_usable(person uuid, file uuid) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT EXISTS(SELECT 1 FROM files f WHERE f.id=file AND f.uploaded_by=person AND NOT file_linked(f.id))
  OR EXISTS(SELECT 1 FROM item_attachments a JOIN work_items w ON w.id=a.item_id
   WHERE a.id=file AND a.deleted_at IS NULL AND (NOT a.draft OR a.uploaded_by=person) AND project_can(w.project_id,person,'project.read'))
  OR EXISTS(SELECT 1 FROM wiki_files x WHERE x.id=file AND (x.page_id IS NULL AND x.uploaded_by=person
   OR can(person,'wiki.read') AND EXISTS(SELECT 1 FROM wiki_pages w WHERE w.id=x.page_id AND w.deleted_at IS NULL AND (w.private_to IS NULL OR w.private_to=person))))
  OR EXISTS(SELECT 1 FROM ai_chat_files x JOIN ai_chats c ON c.id=x.chat_id WHERE x.id=file AND c.person_id=person)
$$;

CREATE OR REPLACE FUNCTION file_linked(file uuid) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT EXISTS(SELECT 1 FROM item_attachments WHERE id=file) OR EXISTS(SELECT 1 FROM wiki_files WHERE id=file)
  OR EXISTS(SELECT 1 FROM ai_chat_files WHERE id=file) OR EXISTS(SELECT 1 FROM item_text_version_files WHERE file_id=file)
$$;

CREATE OR REPLACE FUNCTION pilot_on(project uuid) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT EXISTS(SELECT 1 FROM projects p JOIN ai_settings a ON a.enabled AND EXISTS(SELECT 1 FROM ai_providers v WHERE v.enabled)
  LEFT JOIN ai_project_settings s ON s.project_id=p.id WHERE p.id=project AND coalesce(s.mode,'propose')<>'off')
$$;

ALTER FUNCTION pilot_on(uuid) RENAME TO ai_on;

DO $$
DECLARE t text; r record;
BEGIN
 FOREACH t IN ARRAY ARRAY['chats','chat_files','chat_projects','messages','project_settings','providers','ratings',
  'replies','settings','suggestions','summaries','usage'] LOOP
  FOR r IN SELECT conname AS name FROM pg_constraint WHERE conrelid=('pilot_'||t)::regclass AND conname LIKE 'pilot\_%' LOOP
   EXECUTE format('ALTER TABLE %I RENAME CONSTRAINT %I TO %I', 'pilot_'||t, r.name, 'ai_'||substr(r.name,7));
  END LOOP;
  FOR r IN SELECT i.relname AS name FROM pg_index x JOIN pg_class i ON i.oid=x.indexrelid
   WHERE x.indrelid=('pilot_'||t)::regclass AND i.relname LIKE 'pilot\_%' LOOP
   EXECUTE format('ALTER INDEX %I RENAME TO %I', r.name, 'ai_'||substr(r.name,7));
  END LOOP;
  FOR r IN SELECT s.relname AS name FROM pg_depend d JOIN pg_class s ON s.oid=d.objid
   WHERE d.refobjid=('pilot_'||t)::regclass AND s.relkind='S' AND s.relname LIKE 'pilot\_%' LOOP
   EXECUTE format('ALTER SEQUENCE %I RENAME TO %I', r.name, 'ai_'||substr(r.name,7));
  END LOOP;
 END LOOP;
END $$;

ALTER TABLE pilot_chats RENAME TO ai_chats;
ALTER TABLE pilot_chat_files RENAME TO ai_chat_files;
ALTER TABLE pilot_chat_projects RENAME TO ai_chat_projects;
ALTER TABLE pilot_messages RENAME TO ai_messages;
ALTER TABLE pilot_project_settings RENAME TO ai_project_settings;
ALTER TABLE pilot_providers RENAME TO ai_providers;
ALTER TABLE pilot_ratings RENAME TO ai_ratings;
ALTER TABLE pilot_replies RENAME TO ai_replies;
ALTER TABLE pilot_settings RENAME TO ai_settings;
ALTER TABLE pilot_suggestions RENAME TO ai_suggestions;
ALTER TABLE pilot_summaries RENAME TO ai_summaries;
ALTER TABLE pilot_usage RENAME TO ai_usage;
