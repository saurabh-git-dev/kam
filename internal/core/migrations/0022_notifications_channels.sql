-- description: Channels carry their own boundaries and switches, rules their scope and switch, and Slack's rows go to Slack
-- migrate: up
-- What a channel declares in code, copied here at start-up for the functions to read, and Root's switch.
ALTER TABLE notification_providers
 ADD COLUMN enabled boolean DEFAULT true NOT NULL,
 ADD COLUMN hidden boolean DEFAULT false NOT NULL,
 ADD COLUMN keeps boolean DEFAULT false NOT NULL,
 ADD COLUMN needs_account boolean DEFAULT false NOT NULL,
 ADD COLUMN least_minutes integer DEFAULT 0 NOT NULL,
 ADD COLUMN gather_seconds integer DEFAULT 0 NOT NULL,
 ADD COLUMN bundle text DEFAULT ''::text NOT NULL,
 ADD COLUMN digests text[] DEFAULT '{}'::text[] NOT NULL;
UPDATE notification_providers SET keeps=true WHERE provider='inbox';
UPDATE notification_providers SET least_minutes=15,bundle='all' WHERE provider='email';
UPDATE notification_providers SET gather_seconds=10,bundle='all' WHERE provider='web';

ALTER TABLE notification_rules
 ADD COLUMN scope text DEFAULT 'all'::text NOT NULL,
 ADD COLUMN enabled boolean DEFAULT true NOT NULL;
UPDATE notification_rules SET scope='chosen' WHERE projects<>'{}';

-- Slack's channel is Slack's own now, which makes it again with new defaults: everyone's settings of it start afresh.
DELETE FROM notification_deliveries WHERE provider='slack';
DELETE FROM notification_preferences WHERE provider='slack';
DELETE FROM notification_places WHERE provider='slack';
DELETE FROM notification_providers WHERE provider='slack';
ALTER TABLE notification_deliveries ALTER COLUMN provider DROP DEFAULT;

-- The built-in channels' new defaults.
DELETE FROM notification_rules r USING notification_places pl WHERE pl.id=r.place_id AND pl.person_id IS NULL;
INSERT INTO notification_rules(place_id,position,every_minutes,events,relations)
SELECT pl.id,x.position,x.minutes,x.events,x.relations FROM notification_places pl JOIN (VALUES
 ('inbox',0,0,'{assignee,assignment,comment,"due date","mention unwatched","mention watched",reminder,state,unblocked}'::text[],'{}'::text[]),
 ('email',0,60,'{"mention watched","mention unwatched",assignment,unblocked,comment,state,"due date",priority}','{assigned}'),
 ('email',1,15,'{reminder}','{}'),
 ('web',0,0,'{"mention watched",reminder,"due date"}','{}')
) x(provider,position,minutes,events,relations) ON x.provider=pl.provider WHERE pl.person_id IS NULL;

-- migrate: down
DELETE FROM notification_rules r USING notification_places pl WHERE pl.id=r.place_id AND pl.person_id IS NULL;
INSERT INTO notification_rules(place_id,position,every_minutes,events,priorities,relations)
SELECT pl.id,x.position,x.minutes,x.events,x.priorities,x.relations FROM notification_places pl JOIN (VALUES
 ('inbox',0,0,'{"mention watched","mention unwatched",assignment,reminder,unblocked,state,comment,assignee,"due date",other}'::text[],'{}'::text[],'{}'::text[]),
 ('email',0,60,'{"mention watched","mention unwatched",assignment,reminder,unblocked,state,comment,assignee,"due date",archive,other,priority}','{}','{}'),
 ('web',0,0,'{"mention watched","mention unwatched",reminder}','{}','{}'),
 ('web',1,0,'{"mention watched","mention unwatched",assignment,reminder,unblocked,state,comment,assignee,"due date",archive,other}','{}','{watching}'),
 ('web',2,0,'{"mention watched","mention unwatched",assignment,reminder,unblocked,state,comment,assignee,"due date",archive,other,priority}','{urgent}','{}')
) x(provider,position,minutes,events,priorities,relations) ON x.provider=pl.provider WHERE pl.person_id IS NULL;

-- Slack's channel as it was in core, with its defaults. Slack's migration that made its own has gone back first.
ALTER TABLE notification_deliveries ALTER COLUMN provider SET DEFAULT 'slack'::text;
INSERT INTO notification_providers(provider) VALUES ('slack') ON CONFLICT DO NOTHING;
INSERT INTO notification_places(person_id,provider) SELECT NULL,'slack'
 WHERE NOT EXISTS(SELECT 1 FROM notification_places WHERE person_id IS NULL AND provider='slack');
INSERT INTO notification_rules(place_id,position,every_minutes,events)
SELECT pl.id,0,0,'{"mention watched","mention unwatched",assignment,reminder,unblocked,state,comment}' FROM notification_places pl
WHERE pl.person_id IS NULL AND pl.provider='slack' AND NOT EXISTS(SELECT 1 FROM notification_rules r WHERE r.place_id=pl.id);

-- A rule of chosen projects that lost them all would turn into one of every project: it is dropped instead.
DELETE FROM notification_rules WHERE scope='chosen' AND projects='{}';
DELETE FROM notification_rules WHERE NOT enabled;
ALTER TABLE notification_rules DROP COLUMN scope, DROP COLUMN enabled;

-- Root's switch goes, and with it what a channel that was off still holds would go out: drop it.
DELETE FROM notification_deliveries n USING notification_providers c WHERE c.provider=n.provider AND (NOT c.enabled OR c.hidden);
ALTER TABLE notification_providers DROP COLUMN enabled, DROP COLUMN hidden, DROP COLUMN keeps, DROP COLUMN needs_account,
 DROP COLUMN least_minutes, DROP COLUMN gather_seconds, DROP COLUMN bundle, DROP COLUMN digests;
