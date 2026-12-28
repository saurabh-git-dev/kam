-- description: Where a Pilot session lives, where each message was written and what its answer posted
-- migrate: up
-- The provider's own words, which core stores and hands back without looking inside. place_key names the place
-- among the surface's places, so the next message there finds the same session.
ALTER TABLE pilot_sessions ADD COLUMN place_key text DEFAULT ''::text NOT NULL,
 ADD COLUMN place jsonb,
 ADD CONSTRAINT pilot_sessions_place_key_check CHECK ((length(place_key) <= 300)),
 ADD CONSTRAINT pilot_sessions_place_check CHECK ((place IS NULL) OR (jsonb_typeof(place) = 'object'::text));
CREATE INDEX pilot_sessions_place ON pilot_sessions (person_id, surface, place_key, used_at DESC) WHERE place_key <> ''::text;
ALTER TABLE pilot_messages ADD COLUMN origin jsonb,
 ADD CONSTRAINT pilot_messages_origin_check CHECK ((origin IS NULL) OR (jsonb_typeof(origin) = 'object'::text));
ALTER TABLE pilot_requests ADD COLUMN delivered jsonb,
 ADD CONSTRAINT pilot_requests_delivered_check CHECK ((delivered IS NULL) OR (jsonb_typeof(delivered) = 'object'::text));
-- migrate: down
ALTER TABLE pilot_requests DROP COLUMN delivered;
ALTER TABLE pilot_messages DROP COLUMN origin;
DROP INDEX pilot_sessions_place;
ALTER TABLE pilot_sessions DROP COLUMN place, DROP COLUMN place_key;
