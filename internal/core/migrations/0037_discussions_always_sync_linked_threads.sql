-- description: Discussions: a linked thread is always synced, so a link no longer says whether it is
-- migrate: up
-- A channel that kept nothing keeps its linked threads from now on, as it does when a thread is linked.
UPDATE discussion_channels c SET sync='thread'
WHERE c.sync='off' AND c.archived_at IS NULL
 AND EXISTS(SELECT 1 FROM item_discussion_links l WHERE l.channel_id=c.id AND l.thread_key<>'');
-- Every linked thread is brought in, also one that was brought in before: its messages are read again.
UPDATE item_discussion_links l SET import_due_at=now(),import_cursor=NULL
FROM discussion_channels c
WHERE c.id=l.channel_id AND c.archived_at IS NULL AND l.thread_key<>'';
ALTER TABLE item_discussion_links DROP COLUMN synced;

-- migrate: down
ALTER TABLE item_discussion_links ADD COLUMN synced boolean DEFAULT false NOT NULL;
-- Every linked thread was synced while the column was gone.
UPDATE item_discussion_links SET synced=true WHERE thread_key<>'';
