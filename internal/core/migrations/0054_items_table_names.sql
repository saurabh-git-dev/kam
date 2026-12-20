-- description: Tables are named for what a row is, in the plural: item_links, item_relations, missing_backup_files,
-- sign_in_pauses, unread_starts and pilot_unclear_questions, with their sequences, indexes and constraints. The
-- functions that read them by name are written again with the new names.
-- migrate: up
ALTER TABLE backup_files_gone RENAME TO missing_backup_files;
ALTER TABLE pilot_unclear RENAME TO pilot_unclear_questions;
ALTER TABLE sign_in_paused RENAME TO sign_in_pauses;
ALTER TABLE unread_changes_start RENAME TO unread_starts;
ALTER TABLE work_item_links RENAME TO item_links;
ALTER TABLE work_item_relations RENAME TO item_relations;
ALTER SEQUENCE pilot_unclear_id_seq RENAME TO pilot_unclear_questions_id_seq;
ALTER INDEX pilot_unclear_time RENAME TO pilot_unclear_questions_time;
ALTER SEQUENCE sign_in_paused_id_seq RENAME TO sign_in_pauses_id_seq;
ALTER INDEX work_item_relations_target RENAME TO item_relations_target;
ALTER TABLE missing_backup_files RENAME CONSTRAINT backup_files_gone_pkey TO missing_backup_files_pkey;
ALTER TABLE pilot_unclear_questions RENAME CONSTRAINT pilot_unclear_body_check TO pilot_unclear_questions_body_check;
ALTER TABLE pilot_unclear_questions RENAME CONSTRAINT pilot_unclear_pkey TO pilot_unclear_questions_pkey;
ALTER TABLE sign_in_pauses RENAME CONSTRAINT sign_in_paused_kind_check TO sign_in_pauses_kind_check;
ALTER TABLE sign_in_pauses RENAME CONSTRAINT sign_in_paused_person_id_fkey TO sign_in_pauses_person_id_fkey;
ALTER TABLE sign_in_pauses RENAME CONSTRAINT sign_in_paused_pkey TO sign_in_pauses_pkey;
ALTER TABLE sign_in_pauses RENAME CONSTRAINT sign_in_paused_provider_id_fkey TO sign_in_pauses_provider_id_fkey;
ALTER TABLE item_links RENAME CONSTRAINT work_item_links_added_by_fkey TO item_links_added_by_fkey;
ALTER TABLE item_links RENAME CONSTRAINT work_item_links_item_id_fkey TO item_links_item_id_fkey;
ALTER TABLE item_links RENAME CONSTRAINT work_item_links_item_id_url_key TO item_links_item_id_url_key;
ALTER TABLE item_links RENAME CONSTRAINT work_item_links_pkey TO item_links_pkey;
ALTER TABLE item_links RENAME CONSTRAINT work_item_links_title_check TO item_links_title_check;
ALTER TABLE item_links RENAME CONSTRAINT work_item_links_url_check TO item_links_url_check;
ALTER TABLE item_relations RENAME CONSTRAINT work_item_relations_check TO item_relations_check;
ALTER TABLE item_relations RENAME CONSTRAINT work_item_relations_check1 TO item_relations_check1;
ALTER TABLE item_relations RENAME CONSTRAINT work_item_relations_check2 TO item_relations_check2;
ALTER TABLE item_relations RENAME CONSTRAINT work_item_relations_kind_check TO item_relations_kind_check;
ALTER TABLE item_relations RENAME CONSTRAINT work_item_relations_pkey TO item_relations_pkey;
ALTER TABLE item_relations RENAME CONSTRAINT work_item_relations_project_id_fkey TO item_relations_project_id_fkey;
ALTER TABLE item_relations RENAME CONSTRAINT work_item_relations_project_id_source_id_fkey TO item_relations_project_id_source_id_fkey;
ALTER TABLE item_relations RENAME CONSTRAINT work_item_relations_source_id_target_id_kind_key TO item_relations_source_id_target_id_kind_key;
ALTER TABLE item_relations RENAME CONSTRAINT work_item_relations_target_project_id_fkey TO item_relations_target_project_id_fkey;
ALTER TABLE item_relations RENAME CONSTRAINT work_item_relations_target_project_id_target_id_fkey TO item_relations_target_project_id_target_id_fkey;

CREATE OR REPLACE FUNCTION public.blocker_changed()
 RETURNS trigger
 LANGUAGE plpgsql
AS $function$
BEGIN
 PERFORM note_blocked(r.target_id,NEW.actor) FROM (SELECT target_id FROM item_relations WHERE source_id=NEW.item_id AND kind='blocks' ORDER BY target_id) r;
 RETURN NULL;
END $function$;

CREATE OR REPLACE FUNCTION public.check_relation_parent()
 RETURNS trigger
 LANGUAGE plpgsql
AS $function$
BEGIN
 -- Serialize changes to parents before reading the proposed parent's chain.
 PERFORM pg_advisory_xact_lock(hashtextextended('item_parents', 1));
 IF EXISTS (
   WITH RECURSIVE ancestors(id) AS (
     SELECT NEW.target_id
     UNION
     SELECT r.target_id FROM ancestors a JOIN item_relations r ON r.source_id=a.id
     WHERE r.kind='parent'
   )
   SELECT 1 FROM ancestors WHERE id=NEW.source_id
 ) THEN
   RAISE EXCEPTION 'Circular work item hierarchy' USING ERRCODE='23514', CONSTRAINT='item_parent_acyclic';
 END IF;
 RETURN NEW;
END;
$function$;

CREATE OR REPLACE FUNCTION public.is_blocked(item uuid)
 RETURNS boolean
 LANGUAGE sql
 STABLE
AS $function$
 SELECT EXISTS(SELECT 1 FROM item_relations r JOIN work_items b ON b.id=r.source_id JOIN project_states s ON s.id=b.state_id
  WHERE r.target_id=item AND r.kind='blocks' AND b.archived_at IS NULL AND s.state_group NOT IN ('completed','cancelled'))
$function$;

-- migrate: down
ALTER TABLE item_relations RENAME CONSTRAINT item_relations_target_project_id_target_id_fkey TO work_item_relations_target_project_id_target_id_fkey;
ALTER TABLE item_relations RENAME CONSTRAINT item_relations_target_project_id_fkey TO work_item_relations_target_project_id_fkey;
ALTER TABLE item_relations RENAME CONSTRAINT item_relations_source_id_target_id_kind_key TO work_item_relations_source_id_target_id_kind_key;
ALTER TABLE item_relations RENAME CONSTRAINT item_relations_project_id_source_id_fkey TO work_item_relations_project_id_source_id_fkey;
ALTER TABLE item_relations RENAME CONSTRAINT item_relations_project_id_fkey TO work_item_relations_project_id_fkey;
ALTER TABLE item_relations RENAME CONSTRAINT item_relations_pkey TO work_item_relations_pkey;
ALTER TABLE item_relations RENAME CONSTRAINT item_relations_kind_check TO work_item_relations_kind_check;
ALTER TABLE item_relations RENAME CONSTRAINT item_relations_check2 TO work_item_relations_check2;
ALTER TABLE item_relations RENAME CONSTRAINT item_relations_check1 TO work_item_relations_check1;
ALTER TABLE item_relations RENAME CONSTRAINT item_relations_check TO work_item_relations_check;
ALTER TABLE item_links RENAME CONSTRAINT item_links_url_check TO work_item_links_url_check;
ALTER TABLE item_links RENAME CONSTRAINT item_links_title_check TO work_item_links_title_check;
ALTER TABLE item_links RENAME CONSTRAINT item_links_pkey TO work_item_links_pkey;
ALTER TABLE item_links RENAME CONSTRAINT item_links_item_id_url_key TO work_item_links_item_id_url_key;
ALTER TABLE item_links RENAME CONSTRAINT item_links_item_id_fkey TO work_item_links_item_id_fkey;
ALTER TABLE item_links RENAME CONSTRAINT item_links_added_by_fkey TO work_item_links_added_by_fkey;
ALTER TABLE sign_in_pauses RENAME CONSTRAINT sign_in_pauses_provider_id_fkey TO sign_in_paused_provider_id_fkey;
ALTER TABLE sign_in_pauses RENAME CONSTRAINT sign_in_pauses_pkey TO sign_in_paused_pkey;
ALTER TABLE sign_in_pauses RENAME CONSTRAINT sign_in_pauses_person_id_fkey TO sign_in_paused_person_id_fkey;
ALTER TABLE sign_in_pauses RENAME CONSTRAINT sign_in_pauses_kind_check TO sign_in_paused_kind_check;
ALTER TABLE pilot_unclear_questions RENAME CONSTRAINT pilot_unclear_questions_pkey TO pilot_unclear_pkey;
ALTER TABLE pilot_unclear_questions RENAME CONSTRAINT pilot_unclear_questions_body_check TO pilot_unclear_body_check;
ALTER TABLE missing_backup_files RENAME CONSTRAINT missing_backup_files_pkey TO backup_files_gone_pkey;
ALTER INDEX item_relations_target RENAME TO work_item_relations_target;
ALTER SEQUENCE sign_in_pauses_id_seq RENAME TO sign_in_paused_id_seq;
ALTER INDEX pilot_unclear_questions_time RENAME TO pilot_unclear_time;
ALTER SEQUENCE pilot_unclear_questions_id_seq RENAME TO pilot_unclear_id_seq;
ALTER TABLE item_relations RENAME TO work_item_relations;
ALTER TABLE item_links RENAME TO work_item_links;
ALTER TABLE unread_starts RENAME TO unread_changes_start;
ALTER TABLE sign_in_pauses RENAME TO sign_in_paused;
ALTER TABLE pilot_unclear_questions RENAME TO pilot_unclear;
ALTER TABLE missing_backup_files RENAME TO backup_files_gone;

CREATE OR REPLACE FUNCTION public.blocker_changed()
 RETURNS trigger
 LANGUAGE plpgsql
AS $function$
BEGIN
 PERFORM note_blocked(r.target_id,NEW.actor) FROM (SELECT target_id FROM work_item_relations WHERE source_id=NEW.item_id AND kind='blocks' ORDER BY target_id) r;
 RETURN NULL;
END $function$;

CREATE OR REPLACE FUNCTION public.check_relation_parent()
 RETURNS trigger
 LANGUAGE plpgsql
AS $function$
BEGIN
 -- Serialize changes to parents before reading the proposed parent's chain.
 PERFORM pg_advisory_xact_lock(hashtextextended('item_parents', 1));
 IF EXISTS (
   WITH RECURSIVE ancestors(id) AS (
     SELECT NEW.target_id
     UNION
     SELECT r.target_id FROM ancestors a JOIN work_item_relations r ON r.source_id=a.id
     WHERE r.kind='parent'
   )
   SELECT 1 FROM ancestors WHERE id=NEW.source_id
 ) THEN
   RAISE EXCEPTION 'Circular work item hierarchy' USING ERRCODE='23514', CONSTRAINT='item_parent_acyclic';
 END IF;
 RETURN NEW;
END;
$function$;

CREATE OR REPLACE FUNCTION public.is_blocked(item uuid)
 RETURNS boolean
 LANGUAGE sql
 STABLE
AS $function$
 SELECT EXISTS(SELECT 1 FROM work_item_relations r JOIN work_items b ON b.id=r.source_id JOIN project_states s ON s.id=b.state_id
  WHERE r.target_id=item AND r.kind='blocks' AND b.archived_at IS NULL AND s.state_group NOT IN ('completed','cancelled'))
$function$;
