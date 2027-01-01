-- description: Discussions: updates into an archived channel pause instead of stopping, so those it stopped are on again
-- migrate: up
-- Archiving a channel stopped its subscriptions in the same statement, so at the same time: that tells them from one
-- that the provider stopped. Nothing is posted in an archived channel; they go on once it is restored.
UPDATE item_subscriptions s SET stopped_at=NULL FROM discussion_channels c
WHERE c.id=s.channel_id AND c.archived_at IS NOT NULL AND s.stopped_at=c.archived_at;

-- migrate: down
-- The subscriptions of an archived channel are stopped.
UPDATE item_subscriptions s SET stopped_at=c.archived_at FROM discussion_channels c
WHERE c.id=s.channel_id AND c.archived_at IS NOT NULL AND s.stopped_at IS NULL;
