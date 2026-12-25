-- description: Drop what a delivery noted of its repository, action and subject: only its event and time are read
-- needs: core/0034_drop_unused
-- migrate: up
ALTER TABLE github_deliveries DROP COLUMN repository_id, DROP COLUMN action, DROP COLUMN subject_id, DROP COLUMN subject_number;

-- migrate: down
ALTER TABLE github_deliveries ADD COLUMN repository_id bigint, ADD COLUMN action text DEFAULT ''::text NOT NULL,
    ADD COLUMN subject_id bigint CONSTRAINT github_deliveries_subject_id_check CHECK ((subject_id > 0)),
    ADD COLUMN subject_number bigint CONSTRAINT github_deliveries_subject_number_check CHECK ((subject_number > 0));
ALTER TABLE github_deliveries ALTER COLUMN action DROP DEFAULT;
