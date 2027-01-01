-- name: AddSummaryAnswer :one
-- A message is what makes a chat used, and orders the list.
WITH added AS (INSERT INTO pilot_messages(session_id,role,content,summary,source_hash)
 VALUES(sqlc.arg(session_id)::uuid,'assistant',sqlc.arg(content)::json,sqlc.arg(summary)::jsonb,sqlc.narg(source_hash)::bytea)
 RETURNING session_id,created_at),
used AS (UPDATE pilot_sessions SET used_at=now() WHERE id IN (SELECT session_id FROM added))
SELECT created_at FROM added;

-- name: Messages :many
-- Sub is the sub session whose result a reference message keeps.
SELECT m.id,m.role,m.content,m.ending,m.created_at,m.covers_id,m.request_id,m.state,m.files,r.good,coalesce(r.reason,'')::text AS reason,coalesce(r.note,'')::text AS note,
 coalesce((SELECT s.id::text FROM pilot_sessions s WHERE s.id=m.refers_session_id AND s.parent_id=m.session_id),'')::text AS sub
FROM pilot_messages m JOIN pilot_sessions c ON c.id=m.session_id LEFT JOIN pilot_ratings r ON r.message_id=m.id
WHERE c.id=sqlc.arg(session_id)::uuid AND c.person_id=sqlc.arg(actor)::uuid AND m.role<>'note'
-- A summary comes right after the last message it stands for, also when it was written later, during an answer.
ORDER BY coalesce(m.covers_id,m.id),m.id;

-- name: RateAnswer :execrows
-- Only the person who asked can rate, and the rating does not say who that is.
INSERT INTO pilot_ratings(message_id,good,reason,note)
SELECT m.id,sqlc.arg(good)::boolean,sqlc.arg(reason)::text,sqlc.arg(note)::text FROM pilot_messages m JOIN pilot_sessions c ON c.id=m.session_id
WHERE m.id=sqlc.arg(message)::bigint AND m.role='assistant' AND c.id=sqlc.arg(chat)::uuid AND c.person_id=sqlc.arg(actor)::uuid
ON CONFLICT(message_id) DO UPDATE SET good=excluded.good,reason=excluded.reason,note=excluded.note;

-- name: UnrateAnswer :exec
DELETE FROM pilot_ratings r USING pilot_messages m,pilot_sessions c
WHERE r.message_id=m.id AND c.id=m.session_id AND m.id=sqlc.arg(message)::bigint AND c.id=sqlc.arg(chat)::uuid AND c.person_id=sqlc.arg(actor)::uuid;

-- name: AddMessage :exec
-- A message of Pilot names the request that wrote it. A message, the person's or Pilot's, is what makes a chat used,
-- and orders the list.
-- A person's message keeps where it was written, in the words of the provider that handed it over.
-- In a comment's session, what is written for the comment is public; everything else is private.
WITH added AS (INSERT INTO pilot_messages(session_id,role,content,ending,request_id,origin,files,text,audience)
 VALUES(sqlc.arg(session_id)::uuid,sqlc.arg(role)::text,sqlc.arg(content)::json,sqlc.arg(ending)::text,sqlc.narg(request_id)::bigint,sqlc.narg(origin)::jsonb,sqlc.narg(files)::jsonb,
  sqlc.arg(text)::text,coalesce(nullif(sqlc.arg(audience)::text,''),'private'))
 RETURNING session_id)
UPDATE pilot_sessions SET used_at=now() WHERE id IN (SELECT session_id FROM added);

-- name: DropUnfinishedAnswer :exec
-- An answer that ended early, from its first message on, so a retry answers the same question. Zero drops nothing.
DELETE FROM pilot_messages d WHERE d.session_id=sqlc.arg(session_id)::uuid AND sqlc.arg(first)::bigint>0 AND d.id>=sqlc.arg(first)::bigint;

-- name: LastMessage :one
SELECT coalesce(max(id),0)::bigint FROM pilot_messages WHERE session_id=sqlc.arg(session_id)::uuid;

-- name: SetPrivateAnswerText :exec
-- The private part of an answer, which only the person who asked reads under it, is the text of its last message.
UPDATE pilot_messages SET text=sqlc.arg(body)::text
WHERE id=(SELECT max(m.id) FROM pilot_messages m WHERE m.request_id=sqlc.arg(request_id)::bigint AND m.role='assistant' AND m.audience='private');

-- name: AddSessionSummary :exec
INSERT INTO pilot_messages(session_id,role,content,covers_id,request_id)
VALUES(sqlc.arg(session_id)::uuid,'summary',sqlc.arg(content)::json,sqlc.arg(covers_id)::bigint,sqlc.narg(request_id)::bigint);

-- name: RequestAnswer :one
-- The last message Pilot wrote for a request.
SELECT coalesce(max(id),0)::bigint FROM pilot_messages WHERE session_id=sqlc.arg(session_id)::uuid AND request_id=sqlc.arg(request_id)::bigint AND role='assistant';

-- name: AddWaitingMessage :one
-- A person's message waits in its session until an answer takes it, with every other that waits there. Only so many
-- wait at once; nothing is added past them.
WITH added AS (INSERT INTO pilot_messages(session_id,role,content,text,origin,files,state,audience)
 SELECT sqlc.arg(session_id)::uuid,'user',sqlc.arg(content)::json,sqlc.arg(text)::text,sqlc.narg(origin)::jsonb,sqlc.narg(files)::jsonb,'waiting',sqlc.arg(audience)::text
 WHERE (SELECT count(*) FROM pilot_messages w WHERE w.session_id=sqlc.arg(session_id)::uuid AND w.state='waiting')
  <coalesce((SELECT a.waiting_messages FROM pilot_settings a),10)
 RETURNING id,session_id),
used AS (UPDATE pilot_sessions SET used_at=now() WHERE id IN (SELECT session_id FROM added))
SELECT id FROM added;

-- name: TakeMessages :many
-- The messages an answer takes are written again after everything in their session, in their order: an answer that
-- ran while they waited wrote its own messages after them. Returns their new ids.
WITH gone AS (DELETE FROM pilot_messages WHERE id=ANY(sqlc.arg(ids)::bigint[])
 RETURNING id,session_id,role,content,created_at,origin,files,text,audience)
INSERT INTO pilot_messages(session_id,role,content,created_at,origin,files,text,audience,request_id)
SELECT session_id,role,content,created_at,origin,files,text,audience,sqlc.narg(request_id)::bigint FROM gone ORDER BY id
RETURNING id;

-- name: SetTakenContent :exec
-- A message an answer takes carries what kam tells the model with it: its files, and the context of the question with
-- the last.
UPDATE pilot_messages SET content=sqlc.arg(content)::json WHERE id=sqlc.arg(id)::bigint;

-- name: SetMessageFiles :exec
-- Saves the files of a message back, with the IDs kam chose for them and why it leaves one out.
UPDATE pilot_messages SET files=sqlc.arg(files)::jsonb WHERE id=sqlc.arg(id)::bigint;

-- name: SetFileLeft :execrows
-- Keeps why kam leaves out a file of a message, by the file's ID in kam: an answer that takes the message gives the
-- message a new one.
UPDATE pilot_messages m SET files=(SELECT jsonb_agg(CASE WHEN f.value->>'id'=sqlc.arg(id)::uuid::text
  THEN f.value||jsonb_build_object('left',sqlc.arg(reason)::text) ELSE f.value END ORDER BY f.ordinality) FROM jsonb_array_elements(m.files) WITH ORDINALITY f)
WHERE m.session_id=sqlc.arg(session_id)::uuid AND m.files @> jsonb_build_array(jsonb_build_object('id',sqlc.arg(id)::uuid::text));

-- name: SentFile :one
-- The message of one of the person's sessions that a file came with, by the ID kam chose for the file.
SELECT c.id AS session_id,c.surface,m.origin,m.files,m.created_at FROM pilot_messages m JOIN pilot_sessions c ON c.id=m.session_id
WHERE c.person_id=sqlc.arg(actor)::uuid AND m.files @> jsonb_build_array(jsonb_build_object('id',sqlc.arg(id)::uuid::text)) LIMIT 1;

-- name: HoldMessages :many
-- An answer that failed or stopped holds its messages and every other that waits behind it, until the person runs it
-- again or removes them. What it had written goes.
WITH held AS (UPDATE pilot_messages SET state='held' WHERE session_id=sqlc.arg(session_id)::uuid
  AND (state='waiting' OR role='user' AND text<>'' AND request_id=sqlc.arg(request_id)::bigint AND sqlc.arg(request_id)::bigint<>0)
 RETURNING id,origin),
dropped AS (DELETE FROM pilot_messages d WHERE d.session_id=sqlc.arg(session_id)::uuid AND d.state=''
  AND d.id>(SELECT min(id) FROM held) AND d.id NOT IN (SELECT id FROM held) RETURNING d.id)
SELECT id,origin FROM held ORDER BY id;

-- name: RunHeldAgain :execrows
-- Run again: the held messages wait once more, for an answer that starts now.
UPDATE pilot_messages m SET state='waiting' FROM pilot_sessions c
WHERE m.session_id=c.id AND c.id=sqlc.arg(id)::uuid AND c.person_id=sqlc.arg(actor)::uuid AND m.state='held';

-- name: RemoveHeld :execrows
DELETE FROM pilot_messages m USING pilot_sessions c
WHERE m.session_id=c.id AND c.id=sqlc.arg(id)::uuid AND c.person_id=sqlc.arg(actor)::uuid AND m.state='held';

-- name: ReopenRequest :execrows
-- The messages an interrupted answer took wait again, ahead of those that came after; what it had written goes.
WITH reopened AS (UPDATE pilot_messages SET state='waiting' WHERE request_id=sqlc.arg(request_id)::bigint AND role='user' AND text<>''
 RETURNING id,session_id)
DELETE FROM pilot_messages d USING (SELECT session_id,min(id) AS first FROM reopened GROUP BY session_id) r
WHERE d.session_id=r.session_id AND d.id>r.first AND d.state='' AND d.id NOT IN (SELECT id FROM reopened);

-- name: SessionPassages :many
-- What was said in one of the person's sessions after a message, in order, when its surface is in reach (all when none
-- are given).
SELECT m.id,m.role,m.text,m.created_at,(m.audience='private')::boolean AS private FROM pilot_messages m JOIN pilot_sessions c ON c.id=m.session_id
WHERE c.id=sqlc.arg(session_id)::uuid AND c.person_id=sqlc.arg(actor)::uuid AND m.text<>'' AND m.state='' AND m.role IN ('user','assistant')
 AND m.id>sqlc.arg(after)::bigint AND (sqlc.narg(surfaces)::text[] IS NULL OR c.surface=ANY(sqlc.narg(surfaces)::text[]))
ORDER BY m.id;

-- name: ReadUntil :one
-- How far a session has read another one already.
SELECT coalesce(max(refers_until_id),0)::bigint FROM pilot_messages
WHERE session_id=sqlc.arg(session_id)::uuid AND role='reference' AND refers_session_id=sqlc.arg(refers)::uuid;

-- name: AddReference :exec
-- What an answer took from another session: the passages, and up to which message it read.
INSERT INTO pilot_messages(session_id,role,content,request_id,text,refers_session_id,refers_until_id)
VALUES(sqlc.arg(session_id)::uuid,'reference','[]'::json,sqlc.narg(request_id)::bigint,sqlc.arg(text)::text,sqlc.arg(refers)::uuid,sqlc.arg(until)::bigint);

-- name: SubPassages :many
-- What was said in a sub session after a message, in order. The caller checked that the person may read it.
SELECT m.id,m.role,m.text,m.created_at,(m.audience='private')::boolean AS private FROM pilot_messages m
WHERE m.session_id=sqlc.arg(session_id)::uuid AND m.text<>'' AND m.state='' AND m.role IN ('user','assistant') AND m.id>sqlc.arg(after)::bigint
ORDER BY m.id;

-- name: AddSubResult :exec
-- A sub session's result, kept in its parent as a reference message that the parent's next answers read. Also what a
-- session that goes on from a full one takes along from it.
INSERT INTO pilot_messages(session_id,role,content,text,refers_session_id,refers_until_id)
VALUES(sqlc.arg(session_id)::uuid,'reference',sqlc.arg(content)::json,sqlc.arg(text)::text,sqlc.arg(refers)::uuid,sqlc.arg(until)::bigint);

-- name: StillWaiting :one
-- Whether a message still waits for an answer.
SELECT EXISTS(SELECT 1 FROM pilot_messages WHERE id=sqlc.arg(id)::bigint AND state='waiting')::boolean;

-- name: AddNote :execrows
-- A working note of a session, up to the most it keeps.
INSERT INTO pilot_messages(session_id,role,content,text)
SELECT sqlc.arg(session_id)::uuid,'note',sqlc.arg(content)::json,sqlc.arg(text)::text
WHERE (SELECT count(*) FROM pilot_messages WHERE session_id=sqlc.arg(session_id)::uuid AND role='note')<sqlc.arg(max)::integer;

-- name: SessionNotes :many
SELECT text FROM pilot_messages WHERE session_id=sqlc.arg(session_id)::uuid AND role='note' ORDER BY id;

-- name: ReopenInterrupted :one
-- Run again: the messages that the last answer of the person's session took wait once more, when its app stopped
-- while it ran. What it had written goes. It says how many wait again.
WITH newest AS (SELECT q.id,q.status FROM pilot_requests q JOIN pilot_sessions c ON c.id=q.session_id
  WHERE c.id=sqlc.arg(id)::uuid AND c.person_id=sqlc.arg(actor)::uuid AND q.kind='answer' ORDER BY q.id DESC LIMIT 1),
reopened AS (UPDATE pilot_messages m SET state='waiting' FROM newest
 WHERE newest.status='interrupted' AND m.request_id=newest.id AND m.role='user' AND m.text<>'' RETURNING m.id,m.session_id),
dropped AS (DELETE FROM pilot_messages d USING (SELECT session_id,min(id) AS first FROM reopened GROUP BY session_id) r
 WHERE d.session_id=r.session_id AND d.id>r.first AND d.state='' AND d.id NOT IN (SELECT id FROM reopened) RETURNING d.id)
SELECT count(*)::bigint FROM reopened;
