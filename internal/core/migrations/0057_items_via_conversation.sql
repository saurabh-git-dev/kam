-- description: Changes and counts made through a conversation service say conversation:<kind>, no longer chat:<kind>
-- migrate: up
ALTER TABLE item_activities DROP CONSTRAINT item_activities_via_check;
UPDATE item_activities SET via='conversation:'||substr(via,6) WHERE via LIKE 'chat:_%';
ALTER TABLE item_activities ADD CONSTRAINT item_activities_via_check CHECK (((via = ANY (ARRAY[''::text, 'pilot'::text, 'merge'::text, 'import'::text, 'mention'::text, 'restore'::text])) OR (via ~~ 'app:_%'::text) OR (via ~~ 'conversation:_%'::text)));
UPDATE item_comments SET via='conversation:'||substr(via,6) WHERE via LIKE 'chat:_%';

ALTER TABLE pilot_counts DROP CONSTRAINT pilot_counts_topic_check;
UPDATE pilot_counts SET topic='conversation:'||substr(topic,6) WHERE topic LIKE 'chat:_%';
ALTER TABLE pilot_counts ADD CONSTRAINT pilot_counts_topic_check CHECK (((topic = ANY (ARRAY['request'::text, 'suggestion'::text])) OR (topic ~~ 'conversation:_%'::text)));
-- migrate: down
ALTER TABLE pilot_counts DROP CONSTRAINT pilot_counts_topic_check;
UPDATE pilot_counts SET topic='chat:'||substr(topic,14) WHERE topic LIKE 'conversation:_%';
ALTER TABLE pilot_counts ADD CONSTRAINT pilot_counts_topic_check CHECK (((topic = ANY (ARRAY['request'::text, 'suggestion'::text])) OR (topic ~~ 'chat:_%'::text)));

UPDATE item_comments SET via='chat:'||substr(via,14) WHERE via LIKE 'conversation:_%';
ALTER TABLE item_activities DROP CONSTRAINT item_activities_via_check;
UPDATE item_activities SET via='chat:'||substr(via,14) WHERE via LIKE 'conversation:_%';
ALTER TABLE item_activities ADD CONSTRAINT item_activities_via_check CHECK (((via = ANY (ARRAY[''::text, 'pilot'::text, 'merge'::text, 'import'::text, 'mention'::text, 'restore'::text])) OR (via ~~ 'app:_%'::text) OR (via ~~ 'chat:_%'::text)));
