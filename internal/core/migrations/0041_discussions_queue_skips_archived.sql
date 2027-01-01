-- description: Discussions: nothing waits to be posted in an archived channel
-- migrate: up
-- As before, but for a subscription to an archived channel nothing waits: its updates pause until the channel is back.
CREATE OR REPLACE FUNCTION queue_discussion_post() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 INSERT INTO discussion_posts(item_id,channel_id,thread_key,activity_id,subscription_id)
 SELECT s.item_id,s.channel_id,s.thread_key,NEW.id,s.id FROM item_subscriptions s
 JOIN discussion_channels c ON c.id=s.channel_id AND c.archived_at IS NULL
 WHERE s.item_id=NEW.item_id AND s.stopped_at IS NULL AND (
  NEW.field IN ('state','assignee')
  OR (NEW.field='comment' AND s.comments)
  OR (s.thread_key='' AND NEW.field NOT IN ('comment','comment deleted','comment restored','reaction')))
 ON CONFLICT DO NOTHING;
 RETURN NEW;
END $$;

-- migrate: down
CREATE OR REPLACE FUNCTION queue_discussion_post() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 INSERT INTO discussion_posts(item_id,channel_id,thread_key,activity_id,subscription_id)
 SELECT s.item_id,s.channel_id,s.thread_key,NEW.id,s.id FROM item_subscriptions s
 WHERE s.item_id=NEW.item_id AND s.stopped_at IS NULL AND (
  NEW.field IN ('state','assignee')
  OR (NEW.field='comment' AND s.comments)
  OR (s.thread_key='' AND NEW.field NOT IN ('comment','comment deleted','comment restored','reaction')))
 ON CONFLICT DO NOTHING;
 RETURN NEW;
END $$;
