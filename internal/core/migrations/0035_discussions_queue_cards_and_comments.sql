-- description: Discussions: a comment waits where comments are on, and every change waits for the item's card in a channel
-- migrate: up
-- A status or assignee change waits for each subscription of the item that the provider has not stopped, and a new
-- comment for those with comments on. A subscription to a channel itself has the item's card there, which shows the
-- latest changes, so every other change but a reaction waits for it too.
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

-- migrate: down
-- What the earlier function would not have queued does not wait any more.
DELETE FROM discussion_posts x USING item_activities a
WHERE a.id=x.activity_id AND x.subscription_id IS NOT NULL AND (x.shared_by IS NOT NULL OR a.field NOT IN ('state','assignee'));
CREATE OR REPLACE FUNCTION queue_discussion_post() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 INSERT INTO discussion_posts(item_id,channel_id,thread_key,activity_id,subscription_id)
 SELECT s.item_id,s.channel_id,s.thread_key,NEW.id,s.id FROM item_subscriptions s
 WHERE s.item_id=NEW.item_id AND s.stopped_at IS NULL AND NEW.field IN ('state','assignee');
 RETURN NEW;
END $$;
