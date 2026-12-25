-- description: Changes made and counted in a chat service name its kind
-- migrate: up
-- A change made from a chat service, and what its bot counts, are marked chat:<kind> as apps are app:<name>, so a new
-- chat provider needs no migration. Slack was the only chat service before.
ALTER TABLE item_activities DROP CONSTRAINT item_activities_via_check;
UPDATE item_activities SET via = 'chat:slack' WHERE via = 'slack';
UPDATE item_comments SET via = 'chat:slack' WHERE via = 'slack';
ALTER TABLE item_activities ADD CONSTRAINT item_activities_via_check CHECK (via = ANY (ARRAY['', 'pilot', 'merge', 'import', 'mention', 'restore']) OR via LIKE 'app:_%' OR via LIKE 'chat:_%');

ALTER TABLE pilot_counts DROP CONSTRAINT pilot_counts_topic_check;
UPDATE pilot_counts SET topic = 'chat:slack' WHERE topic = 'slack';
ALTER TABLE pilot_counts ADD CONSTRAINT pilot_counts_topic_check CHECK (topic = ANY (ARRAY['request', 'suggestion']) OR topic LIKE 'chat:_%');
-- migrate: down
-- A change or count of another chat service than Slack has no place in the old checks, which then stop the way down.
ALTER TABLE item_activities DROP CONSTRAINT item_activities_via_check;
UPDATE item_activities SET via = 'slack' WHERE via = 'chat:slack';
UPDATE item_comments SET via = 'slack' WHERE via = 'chat:slack';
ALTER TABLE item_activities ADD CONSTRAINT item_activities_via_check CHECK (((via = ANY (ARRAY[''::text, 'slack'::text, 'pilot'::text, 'merge'::text, 'import'::text, 'mention'::text, 'restore'::text])) OR (via ~~ 'app:_%'::text)));

ALTER TABLE pilot_counts DROP CONSTRAINT pilot_counts_topic_check;
UPDATE pilot_counts SET topic = 'slack' WHERE topic = 'chat:slack';
ALTER TABLE pilot_counts ADD CONSTRAINT pilot_counts_topic_check CHECK ((topic = ANY (ARRAY['slack'::text, 'request'::text, 'suggestion'::text])));
