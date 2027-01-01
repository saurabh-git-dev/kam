-- The stored messages of channels. A provider's writes name a channel of the workspace it is connected to now, so
-- never an archived one. Every read applies the one rule of who may read a channel: only a member, through a
-- membership of their own or of an account of the provider that is linked to them. A provider's member list that was
-- not confirmed for 24 hours counts as empty while that provider is connected (connected holds those kinds), and
-- stays as it was for an archived channel.

-- name: IsSynced :one
-- Whether a message of the thread is stored: the whole channel is, or the thread is linked to a work item.
SELECT coalesce((SELECT c.sync='channel' OR c.sync='thread' AND sqlc.arg(thread)::text<>'' AND EXISTS(SELECT 1 FROM item_discussion_links l
  WHERE l.channel_id=c.id AND l.thread_key=sqlc.arg(thread)::text)
 FROM discussion_channels c
 WHERE c.source=sqlc.arg(provider)::text AND c.key=sqlc.arg(channel)::text AND c.archived_at IS NULL
 ORDER BY c.created_at LIMIT 1),false)::boolean;

-- name: SaveDiscussionMessages :exec
-- One row for a message of the provider. An edit replaces the text. A row that is an entry about a work item keeps
-- its item and kam's own text, whichever of the two came first. What the channel does not sync is left out.
WITH x AS (
 SELECT unnest(sqlc.arg(keys)::text[]) AS key,unnest(sqlc.arg(threads)::text[]) AS thread_key,
  unnest(sqlc.arg(author_workspaces)::text[]) AS author_workspace,unnest(sqlc.arg(author_keys)::text[]) AS author_key,
  unnest(sqlc.arg(texts)::text[]) AS text,unnest(sqlc.arg(sent_ats)::timestamptz[]) AS sent_at,unnest(sqlc.arg(edited_ats)::timestamptz[]) AS edited_at
)
INSERT INTO discussion_messages(channel_id,key,thread_key,author_id,text,sent_at,edited_at)
SELECT c.id,x.key,x.thread_key,a.id,x.text,x.sent_at,x.edited_at
FROM x JOIN discussion_channels c ON c.id=sqlc.arg(channel_id)::uuid
LEFT JOIN discussion_people a ON a.source=c.source AND a.workspace=x.author_workspace AND a.key=x.author_key AND x.author_key<>''
WHERE c.sync='channel' OR c.sync='thread' AND EXISTS(SELECT 1 FROM item_discussion_links l
 WHERE l.channel_id=c.id AND l.thread_key=x.thread_key)
ON CONFLICT(channel_id,key) DO UPDATE SET
 text=CASE WHEN discussion_messages.item_id IS NULL THEN excluded.text ELSE discussion_messages.text END,
 edited_at=CASE WHEN discussion_messages.item_id IS NULL THEN excluded.edited_at ELSE discussion_messages.edited_at END,
 thread_key=excluded.thread_key,
 author_id=coalesce(excluded.author_id,discussion_messages.author_id);

-- name: FindNotice :one
-- The newest message of kam's own app in a channel itself, or in a thread of it, that starts as a notice does: the
-- notice to change in place. There is none when the place was not synced yet as the notice was posted, or the message
-- is no longer kept.
SELECT m.key FROM discussion_messages m JOIN discussion_people a ON a.id=m.author_id
WHERE m.channel_id=sqlc.arg(channel_id)::uuid AND a.kind='self' AND m.key IS NOT NULL
 AND m.thread_key=CASE WHEN sqlc.arg(thread)::text='' THEN m.key ELSE sqlc.arg(thread)::text END
 AND starts_with(m.text,sqlc.arg(start)::text)
ORDER BY m.sent_at DESC,m.id DESC LIMIT 1;

-- name: DeleteDiscussionMessage :exec
DELETE FROM discussion_messages m USING discussion_channels c
WHERE c.id=m.channel_id AND c.source=sqlc.arg(provider)::text AND c.key=sqlc.arg(channel)::text AND c.archived_at IS NULL
 AND m.key=sqlc.arg(message)::text;

-- name: ListDiscussionMessages :many
-- The threads of a channel that the person may read, newest last, each with its messages in order: a page of the
-- threads that started before the cursor, or one thread. A thread starts at its earliest stored message. Unless whole
-- is asked for, a thread of more than four replies gives its first message, the first reply and the last two.
-- An entry about a work item names the item only for someone who may read it.
WITH readable AS (
 SELECT c.id FROM discussion_channels c
 WHERE c.id=sqlc.arg(channel_id)::uuid AND EXISTS(SELECT 1 FROM discussion_members dm JOIN people me ON me.id=sqlc.arg(actor)::uuid AND me.active
  LEFT JOIN discussion_people dp ON dp.id=dm.discussion_person_id
  WHERE dm.channel_id=c.id AND (dm.person_id=me.id OR dp.person_id=me.id
   AND (c.archived_at IS NOT NULL OR NOT c.source=ANY(sqlc.arg(connected)::text[]) OR c.members_synced_at>now()-interval '24 hours')))
), starters AS (
 SELECT s.channel_id,coalesce(s.thread_key,'') AS thread_key,s.sent_at,s.id
 FROM discussion_messages s JOIN readable r ON r.id=s.channel_id
 WHERE (sqlc.arg(thread)::text='' OR s.thread_key=sqlc.arg(thread)::text)
  AND (NOT sqlc.arg(paged)::boolean OR (s.sent_at,s.id)<(sqlc.arg(before_at)::timestamptz,sqlc.arg(before_id)::bigint))
  AND NOT EXISTS(SELECT 1 FROM discussion_messages e
   WHERE e.channel_id=s.channel_id AND e.thread_key=s.thread_key AND (e.sent_at,e.id)<(s.sent_at,s.id))
 ORDER BY s.sent_at DESC,s.id DESC LIMIT sqlc.arg(threads)::int
), ranked AS (
 SELECT m.id,coalesce(m.key,'') AS key,s.thread_key,m.author_id,m.item_id,m.text,m.sent_at,m.edited_at,s.sent_at AS started_at,s.id AS starter_id,
  row_number() OVER (PARTITION BY s.thread_key ORDER BY m.sent_at,m.id) AS position,
  count(*) OVER (PARTITION BY s.thread_key) AS thread_size
 FROM starters s JOIN discussion_messages m ON m.channel_id=s.channel_id AND m.thread_key=s.thread_key
)
SELECT r.id,r.key::text AS key,r.thread_key::text AS thread_key,r.text,r.sent_at,r.edited_at,r.started_at,r.starter_id,r.position::bigint AS position,r.thread_size::bigint AS thread_size,
 coalesce(u.name,a.person_name,a.name,'')::text AS author_name,coalesce(a.kind,'')::text AS author_kind,a.person_id AS author_person_id,
 (r.item_id IS NOT NULL)::boolean AS about_item,
 coalesce(p.key,'')::text AS project_key,(CASE WHEN p.id IS NULL THEN 0 ELSE w.number END)::bigint AS item_number,
 (CASE WHEN p.id IS NULL THEN '' ELSE w.title END)::text AS item_title,
 coalesce(st.name,'')::text AS item_state,coalesce(st.state_group,'')::text AS item_state_group,coalesce(st.icon,'')::text AS item_state_icon
FROM ranked r LEFT JOIN discussion_people a ON a.id=r.author_id LEFT JOIN people u ON u.id=a.person_id
LEFT JOIN work_items w ON w.id=r.item_id
LEFT JOIN projects p ON p.id=w.project_id AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false)
LEFT JOIN project_states st ON st.id=w.state_id AND p.id IS NOT NULL
WHERE sqlc.arg(whole)::boolean OR r.thread_size<=5 OR r.position<=2 OR r.position>r.thread_size-2
ORDER BY r.started_at,r.starter_id,r.position LIMIT 2000;

-- name: SearchDiscussionMessages :many
-- The messages with these words, in their text or the names of their files, in the channels the person may read, best
-- first, optionally of one channel, by an author whose shown name has the given text, or of a period. A name such as
-- release-notes.pdf is found by its whole and by its parts.
WITH named AS (
 SELECT f.message_id,string_agg(f.name||' '||translate(f.name,'._-','   '),' ') AS names FROM discussion_message_files f GROUP BY f.message_id
), found AS (
 SELECT t.id,to_tsvector('english'::regconfig,t.text) AS words FROM discussion_messages t
 WHERE to_tsvector('english'::regconfig,t.text) @@ websearch_to_tsquery('english'::regconfig,sqlc.arg(words)::text)
  AND NOT EXISTS(SELECT 1 FROM discussion_message_files f WHERE f.message_id=t.id)
 UNION ALL
 SELECT t.id,to_tsvector('english'::regconfig,t.text||' '||n.names) FROM discussion_messages t JOIN named n ON n.message_id=t.id
 WHERE to_tsvector('english'::regconfig,t.text||' '||n.names) @@ websearch_to_tsquery('english'::regconfig,sqlc.arg(words)::text)
)
SELECT c.id AS channel_id,c.name AS channel_name,c.source,c.key AS channel_key,coalesce(m.key,'')::text AS key,coalesce(m.thread_key,'')::text AS thread_key,
 m.text,m.sent_at,m.edited_at,coalesce(u.name,a.person_name,a.name,'')::text AS author_name,coalesce(a.kind,'')::text AS author_kind,
 ARRAY(SELECT f.name FROM discussion_message_files f WHERE f.message_id=m.id ORDER BY f.position,f.id)::text[] AS file_names
FROM found JOIN discussion_messages m ON m.id=found.id JOIN discussion_channels c ON c.id=m.channel_id
LEFT JOIN discussion_people a ON a.id=m.author_id LEFT JOIN people u ON u.id=a.person_id
WHERE (sqlc.narg(channel_id)::uuid IS NULL OR c.id=sqlc.narg(channel_id)::uuid)
 AND (sqlc.arg(author)::text='' OR position(lower(sqlc.arg(author)::text) IN lower(coalesce(u.name,a.person_name,a.name,'')))>0)
 AND (sqlc.narg(sent_from)::timestamptz IS NULL OR m.sent_at>=sqlc.narg(sent_from)::timestamptz)
 AND (sqlc.narg(sent_to)::timestamptz IS NULL OR m.sent_at<sqlc.narg(sent_to)::timestamptz)
 AND EXISTS(SELECT 1 FROM discussion_members dm JOIN people me ON me.id=sqlc.arg(actor)::uuid AND me.active
  LEFT JOIN discussion_people dp ON dp.id=dm.discussion_person_id
  WHERE dm.channel_id=c.id AND (dm.person_id=me.id OR dp.person_id=me.id
   AND (c.archived_at IS NOT NULL OR NOT c.source=ANY(sqlc.arg(connected)::text[]) OR c.members_synced_at>now()-interval '24 hours')))
ORDER BY ts_rank(found.words,websearch_to_tsquery('english'::regconfig,sqlc.arg(words)::text)) DESC,m.sent_at DESC,m.id DESC
LIMIT 20;

-- name: DeleteExpiredMessages :execrows
-- Entries about work items go by the same age as other messages, never sooner.
DELETE FROM discussion_messages m USING discussion_channels c
WHERE c.id=m.channel_id AND c.keep_days IS NOT NULL AND m.sent_at<now()-make_interval(days=>c.keep_days);

-- name: CountChannelMessages :one
SELECT count(*) FROM discussion_messages WHERE channel_id=sqlc.arg(channel_id)::uuid;

-- name: ReadDiscussionMessages :many
-- The messages of one channel that the person may read, oldest first: one thread of it, or those of a period.
SELECT c.id AS channel_id,c.name AS channel_name,c.source,c.key AS channel_key,coalesce(m.key,'')::text AS key,coalesce(m.thread_key,'')::text AS thread_key,
 m.text,m.sent_at,m.edited_at,coalesce(u.name,a.person_name,a.name,'')::text AS author_name,coalesce(a.kind,'')::text AS author_kind,
 ARRAY(SELECT f.name FROM discussion_message_files f WHERE f.message_id=m.id ORDER BY f.position,f.id)::text[] AS file_names
FROM discussion_messages m JOIN discussion_channels c ON c.id=m.channel_id
LEFT JOIN discussion_people a ON a.id=m.author_id LEFT JOIN people u ON u.id=a.person_id
WHERE c.id=sqlc.arg(channel_id)::uuid
 AND (sqlc.arg(thread)::text='' OR m.thread_key=sqlc.arg(thread)::text)
 AND (sqlc.narg(sent_from)::timestamptz IS NULL OR m.sent_at>=sqlc.narg(sent_from)::timestamptz)
 AND (sqlc.narg(sent_to)::timestamptz IS NULL OR m.sent_at<sqlc.narg(sent_to)::timestamptz)
 AND EXISTS(SELECT 1 FROM discussion_members dm JOIN people me ON me.id=sqlc.arg(actor)::uuid AND me.active
  LEFT JOIN discussion_people dp ON dp.id=dm.discussion_person_id
  WHERE dm.channel_id=c.id AND (dm.person_id=me.id OR dp.person_id=me.id
   AND (c.archived_at IS NOT NULL OR NOT c.source=ANY(sqlc.arg(connected)::text[]) OR c.members_synced_at>now()-interval '24 hours')))
ORDER BY m.sent_at,m.id LIMIT sqlc.arg(max_rows)::int;
