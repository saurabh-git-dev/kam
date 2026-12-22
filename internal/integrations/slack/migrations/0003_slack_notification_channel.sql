-- description: Slack's notification channel, its boundaries and its default rules
-- needs: core/0027_notifications_digests
-- migrate: up
INSERT INTO notification_providers(provider,needs_account,gather_seconds,bundle) VALUES ('slack',true,30,'item');
INSERT INTO notification_places(person_id,provider) VALUES (NULL,'slack');
INSERT INTO notification_rules(place_id,position,schedule,minutes,events)
SELECT id,0,'every_minute',0,'{assignment,comment,"mention unwatched","mention watched",reminder,state,unblocked}' FROM notification_places
WHERE person_id IS NULL AND provider='slack';

-- migrate: down
DELETE FROM notification_deliveries WHERE provider='slack';
DELETE FROM notification_preferences WHERE provider='slack';
DELETE FROM notification_places WHERE provider='slack';
DELETE FROM notification_providers WHERE provider='slack';
