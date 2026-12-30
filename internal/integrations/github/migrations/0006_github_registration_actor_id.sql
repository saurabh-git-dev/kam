-- description: The person who registers a GitHub App is actor_id
-- needs: core/0061_items_person_id_columns
-- migrate: up
ALTER TABLE github_app_registration_states RENAME COLUMN actor TO actor_id;
ALTER TABLE github_app_registration_states RENAME CONSTRAINT github_app_registration_states_actor_fkey TO github_app_registration_states_actor_id_fkey;
-- migrate: down
ALTER TABLE github_app_registration_states RENAME CONSTRAINT github_app_registration_states_actor_id_fkey TO github_app_registration_states_actor_fkey;
ALTER TABLE github_app_registration_states RENAME COLUMN actor_id TO actor;
