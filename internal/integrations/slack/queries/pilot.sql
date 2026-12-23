-- name: SlackThreadItems :many
-- The items linked to a thread. Core says which of them the person may read.
SELECT item_id FROM slack_item_threads
WHERE team_id=sqlc.arg(team_id)::text AND channel_id=sqlc.arg(channel_id)::text AND thread_ts=sqlc.arg(thread_ts)::text
ORDER BY linked_at,item_id;

-- name: LinkedSlackAccounts :many
-- The people who linked these Slack accounts. Core says which of them are active, and their names.
SELECT slack_user_id,person_id FROM slack_account_links
WHERE team_id=sqlc.arg(team_id)::text AND slack_user_id=ANY(sqlc.arg(slack_user_ids)::text[]);

-- name: SlackMembersOf :many
SELECT slack_user_id,person_id FROM slack_account_links
WHERE team_id=sqlc.arg(team_id)::text AND person_id=ANY(sqlc.arg(people)::uuid[]);

-- name: UnlinkSlackItemThread :execrows
-- Core said that the person may edit the item.
DELETE FROM slack_item_threads
WHERE item_id=sqlc.arg(item_id)::uuid AND channel_id=sqlc.arg(channel_id)::text AND thread_ts=sqlc.arg(thread_ts)::text;

-- name: CancelUndoneThreadPosts :exec
-- A thread that has not been told about a change does not hear about its undo either, as core does for people.
WITH threads_waiting AS (
 DELETE FROM slack_thread_posts x WHERE x.activity_id=ANY(sqlc.arg(undone)::bigint[]) AND x.sent_at IS NULL RETURNING x.thread_id
)
DELETE FROM slack_thread_posts r WHERE r.activity_id=ANY(sqlc.arg(reverted)::bigint[]) AND r.thread_id IN (SELECT thread_id FROM threads_waiting);
