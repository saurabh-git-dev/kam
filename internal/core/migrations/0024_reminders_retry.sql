-- description: A reminder run's next channel attempt apart from when it shows
-- migrate: up
-- When the channels still to send a run to are tried next. deliver_at stays when the run shows in the inbox, which
-- only a snooze moves.
ALTER TABLE reminder_runs ADD COLUMN retry_at timestamp with time zone;
UPDATE reminder_runs SET retry_at = deliver_at WHERE pending <> '{}'::text[];
DROP INDEX reminder_runs_pending;
CREATE INDEX reminder_runs_pending ON reminder_runs (retry_at) WHERE pending <> '{}'::text[];
-- migrate: down
DROP INDEX reminder_runs_pending;
UPDATE reminder_runs SET deliver_at = greatest(deliver_at, retry_at) WHERE pending <> '{}'::text[];
ALTER TABLE reminder_runs DROP COLUMN retry_at;
CREATE INDEX reminder_runs_pending ON reminder_runs (deliver_at) WHERE pending <> '{}'::text[];
