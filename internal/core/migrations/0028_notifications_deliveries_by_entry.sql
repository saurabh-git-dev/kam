-- description: What waits to go out points at the inbox entry, so reminder runs go through it beside item changes
-- migrate: up
-- A delivery's entry and its person go together, so one person's entry never goes to another.
ALTER TABLE inbox_entries ADD CONSTRAINT inbox_entries_id_recipient_key UNIQUE (id, recipient_id);
ALTER TABLE notification_deliveries
 DROP CONSTRAINT notification_deliveries_person_id_activity_id_fkey,
 DROP CONSTRAINT notification_deliveries_pkey,
 ADD COLUMN entry_id bigint;
DROP INDEX notification_deliveries_entry;
UPDATE notification_deliveries n SET entry_id=e.id FROM inbox_entries e
WHERE e.recipient_id=n.person_id AND e.item_activity_id=n.activity_id;
ALTER TABLE notification_deliveries
 ALTER COLUMN entry_id SET NOT NULL,
 DROP COLUMN activity_id,
 ADD CONSTRAINT notification_deliveries_pkey PRIMARY KEY (entry_id, provider),
 ADD CONSTRAINT notification_deliveries_entry_id_person_id_fkey FOREIGN KEY (entry_id, person_id)
  REFERENCES inbox_entries(id, recipient_id) ON DELETE CASCADE;
CREATE INDEX notification_deliveries_person ON notification_deliveries (person_id, provider);

-- A run still waiting for channels waits in each of them, as many tries in and due when it was to be tried next.
INSERT INTO notification_deliveries(entry_id,person_id,provider,due_at,attempts,batch_started,minutes,schedule)
SELECT e.id,x.person_id,c.provider,coalesce(x.retry_at,now()),x.attempts,x.created_at,NULL,'every_minute'
FROM reminder_runs x JOIN inbox_entries e ON e.reminder_run_id=x.id
CROSS JOIN LATERAL unnest(x.pending) AS p(provider) JOIN notification_channels c ON c.provider=p.provider;
DROP INDEX reminder_runs_pending;
ALTER TABLE reminder_runs DROP COLUMN pending, DROP COLUMN attempts, DROP COLUMN retry_at, DROP COLUMN deliver_at;

-- migrate: down
ALTER TABLE reminder_runs
 ADD COLUMN deliver_at timestamp with time zone,
 ADD COLUMN pending text[] DEFAULT '{}'::text[] NOT NULL,
 ADD COLUMN attempts integer DEFAULT 0 NOT NULL,
 ADD COLUMN retry_at timestamp with time zone;
UPDATE reminder_runs x SET deliver_at=e.at FROM inbox_entries e WHERE e.reminder_run_id=x.id;
UPDATE reminder_runs x SET pending=d.providers,attempts=d.attempts,retry_at=d.due
FROM (SELECT e.reminder_run_id,array_agg(n.provider ORDER BY n.provider) AS providers,max(n.attempts) AS attempts,min(n.due_at) AS due
 FROM notification_deliveries n JOIN inbox_entries e ON e.id=n.entry_id WHERE e.reminder_run_id IS NOT NULL GROUP BY e.reminder_run_id) d
WHERE d.reminder_run_id=x.id;
CREATE INDEX reminder_runs_pending ON reminder_runs (retry_at) WHERE (pending <> '{}'::text[]);
DELETE FROM notification_deliveries n USING inbox_entries e WHERE e.id=n.entry_id AND e.item_activity_id IS NULL;

DROP INDEX notification_deliveries_person;
ALTER TABLE notification_deliveries
 DROP CONSTRAINT notification_deliveries_entry_id_person_id_fkey,
 DROP CONSTRAINT notification_deliveries_pkey,
 ADD COLUMN activity_id bigint;
UPDATE notification_deliveries n SET activity_id=e.item_activity_id FROM inbox_entries e WHERE e.id=n.entry_id;
ALTER TABLE notification_deliveries
 ALTER COLUMN activity_id SET NOT NULL,
 DROP COLUMN entry_id,
 ADD CONSTRAINT notification_deliveries_pkey PRIMARY KEY (person_id, provider, activity_id),
 ADD CONSTRAINT notification_deliveries_person_id_activity_id_fkey FOREIGN KEY (person_id, activity_id)
  REFERENCES inbox_entries(recipient_id, item_activity_id) ON DELETE CASCADE;
CREATE INDEX notification_deliveries_entry ON notification_deliveries (person_id, activity_id);
ALTER TABLE inbox_entries DROP CONSTRAINT inbox_entries_id_recipient_key;
