-- description: The person who shared a Slack file is actor_id
-- needs: core/0061_items_person_id_columns
-- migrate: up
ALTER TABLE slack_files RENAME COLUMN actor TO actor_id;
ALTER TABLE slack_files RENAME CONSTRAINT slack_files_actor_fkey TO slack_files_actor_id_fkey;
-- migrate: down
ALTER TABLE slack_files RENAME CONSTRAINT slack_files_actor_id_fkey TO slack_files_actor_fkey;
ALTER TABLE slack_files RENAME COLUMN actor_id TO actor;
