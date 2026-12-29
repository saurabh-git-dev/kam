-- description: An answer of Pilot may end without an answer after its lookups; endings are checked by the app
-- migrate: up
ALTER TABLE pilot_messages DROP CONSTRAINT pilot_messages_ending_check;
-- migrate: down
UPDATE pilot_messages SET ending='failed' WHERE ending NOT IN ('', 'stopped', 'cut_off', 'declined', 'limit', 'failed');
ALTER TABLE pilot_messages ADD CONSTRAINT pilot_messages_ending_check CHECK ((ending = ANY (ARRAY[''::text, 'stopped'::text, 'cut_off'::text, 'declined'::text, 'limit'::text, 'failed'::text])));
