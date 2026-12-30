-- Every read and write below leaves out pages that are private to someone else.
-- name: WikiIndex :many
SELECT w.id,w.parent_id,w.title,(w.private_to IS NOT NULL)::boolean AS private,
 -- A shared page can only be taken away from everyone by who made it, or by someone who manages the wiki.
 (w.private_to IS NOT NULL OR can(m.person_id,'wiki.manage') OR can(m.person_id,'wiki.write') AND (w.created_by=m.person_id))::boolean AS can_hide FROM wiki_pages w
CROSS JOIN person_roles m
WHERE m.person_id=$1 AND can(m.person_id,'wiki.read') AND w.deleted_at IS NULL AND (w.private_to IS NULL OR w.private_to=m.person_id) ORDER BY lower(w.title),w.id;

-- name: DeletedWikiPages :many
SELECT w.id,w.title,w.deleted_at,p.name AS deleted_by,(w.private_to IS NOT NULL)::boolean AS private FROM wiki_pages w
JOIN person_roles m ON can(m.person_id,'wiki.write') JOIN people p ON p.id=w.deleted_by
WHERE m.person_id=sqlc.arg(actor)::uuid AND w.deleted_at IS NOT NULL AND (w.private_to IS NULL OR w.private_to=sqlc.arg(actor)::uuid) ORDER BY w.deleted_at DESC,w.id;

-- name: LockWikiPage :one
-- New pages under this one wait for the lock, so they cannot appear while it is being deleted.
SELECT w.id FROM wiki_pages w JOIN person_roles m ON can(m.person_id,'wiki.write')
WHERE m.person_id=sqlc.arg(actor)::uuid AND w.id=sqlc.arg(id)::uuid AND w.deleted_at IS NULL AND (w.private_to IS NULL OR w.private_to=sqlc.arg(actor)::uuid) FOR UPDATE OF w;

-- name: DeleteWikiPage :execrows
-- Pages under it have to go first, so nothing disappears unnoticed.
UPDATE wiki_pages w SET deleted_at=now(),deleted_by=sqlc.arg(actor)::uuid
WHERE w.id=sqlc.arg(id)::uuid AND w.deleted_at IS NULL
 AND NOT EXISTS(SELECT 1 FROM wiki_pages c WHERE c.parent_id=w.id AND c.deleted_at IS NULL);

-- name: RestoreWikiPage :execrows
-- A page comes back at the top level when its parent is still deleted, or is now private or shared when this page is not.
UPDATE wiki_pages w SET deleted_at=NULL,deleted_by=NULL,
 parent_id=(SELECT c.id FROM wiki_pages c WHERE c.id=w.parent_id AND c.deleted_at IS NULL AND c.private_to IS NOT DISTINCT FROM w.private_to FOR SHARE)
FROM person_roles m WHERE m.person_id=sqlc.arg(actor)::uuid AND can(m.person_id,'wiki.write') AND w.id=sqlc.arg(id)::uuid AND w.deleted_at IS NOT NULL AND (w.private_to IS NULL OR w.private_to=sqlc.arg(actor)::uuid);

-- name: LoosenTitleTrigrams :exec
-- Until the transaction ends, a title is close to what was typed when it holds half of its trigrams in a row.
-- pg_trgm's default of 0.6 misses one wrong letter in a word of six.
SELECT set_config('pg_trgm.word_similarity_threshold','0.5',true);

-- name: SearchWiki :many
-- Shared pages are open to everyone who can read the wiki, private ones to one person. doc holds each page's words,
-- weighted title first. Titles close to what was typed, for a misspelled word, come after the pages with the words.
SELECT w.id,w.title,(w.private_to IS NOT NULL)::boolean AS private,count(*) OVER()::bigint AS total,
 -- The excerpt is cut from the text without its Markdown (table rows, links, marks), so it never ends inside a mark.
 ts_headline('english'::regconfig,regexp_replace(regexp_replace(regexp_replace(regexp_replace(regexp_replace(regexp_replace(plain_mentions(w.body),
  '^[ \t]*(```|~~~).*$|^[ \t]*\|?[ \t]*:?-{3,}:?[ \t]*(\|[ \t]*:?-*:?[ \t]*)*\|?[ \t]*$|^[ \t]*([-*_][ \t]*){3,}$','','gn'),
  '^[ \t]*\|[ \t]*|[ \t]*\|[ \t]*$','','gn'),'[ \t]*\|[ \t]*',' · ','g'),
  '^[ \t]*(>[ \t]?)*(#{1,6}[ \t]+|([-*+]|[0-9]+[.)])[ \t]+(\[[ xX]\][ \t]+)?)?','','gn'),
  '!?\[([^]\n]*)\]\([^)\n]*\)','\1','g'),'\*+|~~|`+','','g'),asked.words,'StartSel="",StopSel="",MaxWords=35,MinWords=15')::text AS excerpt
FROM wiki_pages w JOIN person_roles m ON m.person_id=sqlc.arg(actor)::uuid AND can(m.person_id,'wiki.read')
CROSS JOIN (SELECT websearch_to_tsquery('english'::regconfig,sqlc.arg(search)::text) AS words,lower(btrim(sqlc.arg(search)::text)) AS plain,
 -- What was typed without the words marked with a minus, and any of the words marked.
 lower(btrim(regexp_replace(sqlc.arg(search)::text,'(^|\s)-\S+','','g'))) AS kept,
 (SELECT string_agg(quote_literal(x.lexeme),' | ') FROM unnest(to_tsvector('english'::regconfig,
  (SELECT string_agg(m[1],' ') FROM regexp_matches(sqlc.arg(search)::text,'(?:^|\s)-(\S+)','g') m))) x)::tsquery AS unwanted) asked
WHERE w.deleted_at IS NULL AND (w.private_to IS NULL OR w.private_to=sqlc.arg(actor)::uuid) AND (w.doc @@ asked.words OR strpos(lower(w.title),asked.plain)>0
  OR (char_length(asked.kept)>=4 AND asked.kept <% lower(w.title) AND NOT coalesce(w.doc @@ asked.unwanted,false)))
ORDER BY (strpos(lower(w.title),asked.plain)>0) DESC,(w.doc @@ asked.words) DESC,ts_rank(w.doc,asked.words) DESC,
 word_similarity(asked.kept,lower(w.title)) DESC,w.updated_at DESC LIMIT sqlc.arg(max_rows)::int;

-- name: WikiPage :one
SELECT w.id,w.title,w.body,w.revision,w.updated_at,p.name AS editor,(w.private_to IS NOT NULL)::boolean AS private
FROM wiki_pages w CROSS JOIN person_roles m JOIN people p ON p.id=w.updated_by
WHERE m.person_id=$1 AND can(m.person_id,'wiki.read') AND w.id=$2 AND w.deleted_at IS NULL AND (w.private_to IS NULL OR w.private_to=m.person_id);

-- name: CreateWikiPage :one
-- A page under another one is private when that one is. The lock waits for a parent that is being moved.
INSERT INTO wiki_pages(title,body,updated_by,created_by,parent_id,private_to)
SELECT sqlc.arg(title)::text,sqlc.arg(body)::text,m.person_id,m.person_id,sqlc.narg(parent_id)::uuid,
 CASE WHEN sqlc.narg(parent_id)::uuid IS NOT NULL THEN (SELECT w.private_to FROM wiki_pages w WHERE w.id=sqlc.narg(parent_id)::uuid FOR SHARE)
  WHEN sqlc.arg(private)::boolean THEN m.person_id END
FROM person_roles m WHERE m.person_id=$1 AND can(m.person_id,'wiki.write')
 AND (sqlc.narg(parent_id)::uuid IS NULL OR EXISTS(SELECT 1 FROM wiki_pages w WHERE w.id=sqlc.narg(parent_id)::uuid AND w.deleted_at IS NULL
  AND (w.private_to IS NULL OR w.private_to=m.person_id) FOR SHARE))
RETURNING id;

-- name: LockWikiMoves :exec
-- One move at a time, so two of them cannot put pages under each other.
SELECT pg_advisory_xact_lock(hashtextextended('wiki-moves',0));

-- name: WikiPageIsUnder :one
WITH RECURSIVE up AS (
 SELECT w.id,w.parent_id FROM wiki_pages w WHERE w.id=sqlc.arg(id)::uuid
 UNION SELECT w.id,w.parent_id FROM wiki_pages w JOIN up ON w.id=up.parent_id
) SELECT EXISTS(SELECT 1 FROM up WHERE up.id=sqlc.arg(parent_id)::uuid)::boolean;

-- name: MoveWikiPage :one
-- Under another page it becomes private or shared like that one. Nothing is returned without access to both.
UPDATE wiki_pages w SET parent_id=sqlc.narg(parent_id)::uuid,
 private_to=CASE WHEN sqlc.narg(parent_id)::uuid IS NOT NULL THEN (SELECT x.private_to FROM wiki_pages x WHERE x.id=sqlc.narg(parent_id)::uuid FOR SHARE)
  WHEN sqlc.arg(private)::boolean THEN m.person_id END
FROM person_roles m WHERE m.person_id=sqlc.arg(actor)::uuid AND can(m.person_id,'wiki.write') AND w.id=sqlc.arg(id)::uuid AND w.deleted_at IS NULL AND (w.private_to IS NULL OR w.private_to=m.person_id)
 AND (sqlc.narg(parent_id)::uuid IS NULL OR EXISTS(SELECT 1 FROM wiki_pages x WHERE x.id=sqlc.narg(parent_id)::uuid AND x.deleted_at IS NULL
  AND (x.private_to IS NULL OR x.private_to=m.person_id) FOR SHARE))
RETURNING (w.private_to IS NOT NULL)::boolean AS private,(w.created_by=m.person_id)::boolean AS mine,can(m.person_id,'wiki.manage')::boolean AS by_manager;

-- name: MoveWikiPagesUnder :many
-- One level at a time: pages that someone adds meanwhile are found in the next round. Deleted pages stay as they are.
UPDATE wiki_pages w SET private_to=p.private_to FROM wiki_pages p
WHERE p.id=w.parent_id AND p.deleted_at IS NULL AND w.deleted_at IS NULL
 AND w.private_to IS DISTINCT FROM p.private_to
RETURNING (w.created_by=sqlc.arg(actor)::uuid)::boolean AS mine;

-- name: EditWikiPage :one
UPDATE wiki_pages w SET title=$1,body=$2,revision=w.revision+1,updated_at=now(),updated_by=m.person_id
FROM person_roles m WHERE m.person_id=$3
 AND can(m.person_id,'wiki.write') AND w.id=$4 AND w.revision=$5 AND w.deleted_at IS NULL AND (w.private_to IS NULL OR w.private_to=m.person_id) RETURNING w.id;

-- name: CanWriteWiki :one
-- Without a page the answer is about the wiki itself.
SELECT m.person_id FROM person_roles m WHERE m.person_id=sqlc.arg(actor)::uuid AND can(m.person_id,'wiki.write')
 AND (sqlc.narg(page_id)::uuid IS NULL OR EXISTS(SELECT 1 FROM wiki_pages w WHERE w.id=sqlc.narg(page_id)::uuid AND w.deleted_at IS NULL AND (w.private_to IS NULL OR w.private_to=m.person_id)));

-- name: AddWikiFile :one
-- replaces is the file this one is a new version of. Only files that this person could change count. The stored
-- file, and its link to the page, or to no page yet.
WITH writer AS (
 SELECT m.person_id FROM person_roles m WHERE m.person_id=sqlc.arg(actor)::uuid AND can(m.person_id,'wiki.write')
  AND (sqlc.narg(page_id)::uuid IS NULL OR EXISTS(SELECT 1 FROM wiki_pages w WHERE w.id=sqlc.narg(page_id)::uuid AND w.deleted_at IS NULL AND (w.private_to IS NULL OR w.private_to=m.person_id)))
), stored AS (
 INSERT INTO files(id,file_name,size_bytes,uploaded_by,media_type,sha256,modified_ms)
 SELECT sqlc.arg(id)::uuid,sqlc.arg(file_name)::text,sqlc.arg(size_bytes)::bigint,person_id,sqlc.arg(media_type)::text,sqlc.arg(digest)::text,nullif(sqlc.arg(modified)::bigint,0)
 FROM writer RETURNING id,uploaded_by
)
INSERT INTO wiki_files(id,page_id,uploaded_by,version_of)
SELECT s.id,sqlc.narg(page_id)::uuid,s.uploaded_by,
 (SELECT o.version_of FROM wiki_files o LEFT JOIN wiki_pages w ON w.id=o.page_id WHERE o.id=sqlc.narg(replaces)::uuid
  AND CASE WHEN o.page_id IS NULL THEN o.uploaded_by=s.uploaded_by ELSE w.deleted_at IS NULL AND (w.private_to IS NULL OR w.private_to=s.uploaded_by) AND o.page_id=coalesce(sqlc.narg(page_id)::uuid,o.page_id) END
  LIMIT 1)
FROM stored s RETURNING id;

-- name: ListWikiFiles :many
SELECT f.id,n.file_name,n.size_bytes,f.created_at,u.name AS uploader,n.media_type,n.sha256,coalesce(n.modified_ms,0)::bigint AS modified_ms,EXISTS(SELECT 1 FROM missing_files x WHERE x.id=f.id)::boolean AS missing,f.version_of,f.version
FROM wiki_files f JOIN files n ON n.id=f.id JOIN person_roles m ON m.person_id=sqlc.arg(actor)::uuid AND can(m.person_id,'wiki.read') JOIN people u ON u.id=f.uploaded_by
WHERE f.page_id=sqlc.arg(page_id)::uuid
 AND EXISTS(SELECT 1 FROM wiki_pages w WHERE w.id=f.page_id AND w.deleted_at IS NULL AND (w.private_to IS NULL OR w.private_to=sqlc.arg(actor)::uuid)) ORDER BY f.created_at,f.id;

-- name: RemoveWikiFile :execrows
-- Takes the file off the pages; where else it is linked keeps it. The bytes go once nothing links to it.
DELETE FROM wiki_files f USING person_roles m
WHERE f.id=sqlc.arg(id)::uuid AND EXISTS(SELECT 1 FROM wiki_pages w WHERE w.id=f.page_id AND w.deleted_at IS NULL AND (w.private_to IS NULL OR w.private_to=sqlc.arg(actor)::uuid)) AND m.person_id=sqlc.arg(actor)::uuid AND can(m.person_id,'wiki.write');

-- name: WikiPeople :many
-- Who can be named in comments. Only people who can write see the list.
SELECT p.id,p.name FROM person_roles x JOIN people p ON p.id=x.person_id
WHERE p.active AND NOT p.machine AND EXISTS(SELECT 1 FROM person_roles m WHERE m.person_id=sqlc.arg(actor)::uuid AND can(m.person_id,'wiki.write'))
ORDER BY lower(p.name),p.id;
-- name: WikiVersions :many
-- Someone who can open the page sees its earlier texts, except those from when it was private to someone else.
SELECT v.revision,v.title,v.edited_at,p.name AS editor,length(v.body)::int AS size FROM wiki_versions v
JOIN wiki_pages w ON w.id=v.page_id AND w.deleted_at IS NULL AND (w.private_to IS NULL OR w.private_to=sqlc.arg(actor)::uuid)
JOIN person_roles m ON m.person_id=sqlc.arg(actor)::uuid AND can(m.person_id,'wiki.read')
JOIN people p ON p.id=v.edited_by
WHERE v.page_id=sqlc.arg(page_id)::uuid AND (v.private_to IS NULL OR v.private_to=sqlc.arg(actor)::uuid)
 AND (sqlc.narg(before)::int IS NULL OR v.revision<sqlc.narg(before)::int)
ORDER BY v.revision DESC LIMIT 500;

-- name: WikiVersion :one
SELECT v.revision,v.title,v.body,v.edited_at,p.name AS editor FROM wiki_versions v
JOIN wiki_pages w ON w.id=v.page_id AND w.deleted_at IS NULL AND (w.private_to IS NULL OR w.private_to=sqlc.arg(actor)::uuid)
JOIN person_roles m ON m.person_id=sqlc.arg(actor)::uuid AND can(m.person_id,'wiki.read')
JOIN people p ON p.id=v.edited_by
WHERE v.page_id=sqlc.arg(page_id)::uuid AND v.revision=sqlc.arg(revision)::int AND (v.private_to IS NULL OR v.private_to=sqlc.arg(actor)::uuid);

-- name: WikiWriters :many
-- Who has the page open for writing now. Everyone who can read the page may know.
SELECT DISTINCT p.id,p.name FROM wiki_drafts d JOIN wiki_draft_people x ON x.draft=d.id AND x.seen_at>now()-interval '45 seconds' JOIN people p ON p.id=x.person_id
JOIN wiki_pages w ON w.id=d.page_id AND w.deleted_at IS NULL AND (w.private_to IS NULL OR w.private_to=sqlc.arg(actor)::uuid)
JOIN person_roles m ON m.person_id=sqlc.arg(actor)::uuid AND can(m.person_id,'wiki.read')
WHERE d.page_id=sqlc.arg(page_id)::uuid AND p.id<>sqlc.arg(actor)::uuid ORDER BY p.name,p.id;

-- name: OpenWikiDraft :one
-- The draft of a page, for people who can write it. The lock keeps the steps of one draft in order.
SELECT d.id,d.revision,d.published,w.revision AS page_revision,coalesce((SELECT max(s.id) FROM wiki_draft_steps s WHERE s.draft=d.id),0)::bigint AS last_step FROM wiki_drafts d
JOIN wiki_pages w ON w.id=d.page_id AND w.deleted_at IS NULL AND (w.private_to IS NULL OR w.private_to=sqlc.arg(actor)::uuid)
JOIN person_roles m ON m.person_id=sqlc.arg(actor)::uuid AND can(m.person_id,'wiki.write')
WHERE d.page_id=sqlc.arg(page_id)::uuid FOR UPDATE OF d;

-- name: DropIdleWikiDraft :execrows
-- A draft that says the same as the page is only kept while someone has it open.
DELETE FROM wiki_drafts d WHERE d.id=sqlc.arg(draft)::uuid AND NOT EXISTS(SELECT 1 FROM wiki_draft_steps s WHERE s.draft=d.id AND s.id>d.published)
 AND NOT EXISTS(SELECT 1 FROM wiki_draft_people x WHERE x.draft=d.id AND x.seen_at>now()-interval '45 seconds');

-- name: StartWikiDraft :one
-- Only from the text that is published now, and only when nobody else was first.
INSERT INTO wiki_drafts(page_id,revision) SELECT w.id,w.revision FROM wiki_pages w
JOIN person_roles m ON m.person_id=sqlc.arg(actor)::uuid AND can(m.person_id,'wiki.write')
WHERE w.id=sqlc.arg(page_id)::uuid AND w.revision=sqlc.arg(revision)::int AND w.deleted_at IS NULL AND (w.private_to IS NULL OR w.private_to=sqlc.arg(actor)::uuid)
ON CONFLICT(page_id) DO NOTHING RETURNING id;

-- name: AddWikiDraftStep :one
INSERT INTO wiki_draft_steps(draft,data) VALUES(sqlc.arg(draft)::uuid,sqlc.arg(data)::bytea) RETURNING id;

-- name: WikiDraftSteps :many
SELECT id,data FROM wiki_draft_steps WHERE draft=sqlc.arg(draft)::uuid AND id>sqlc.arg(after)::bigint ORDER BY id;

-- name: WikiDraftSize :one
SELECT coalesce(sum(length(data)),0)::bigint FROM wiki_draft_steps WHERE draft=sqlc.arg(draft)::uuid;

-- name: CompactWikiDraft :exec
-- One step that says the same as all steps up to it takes their place.
WITH gone AS (DELETE FROM wiki_draft_steps s WHERE s.draft=sqlc.arg(draft)::uuid AND s.id<sqlc.arg(upto)::bigint)
UPDATE wiki_draft_steps s SET data=sqlc.arg(data)::bytea WHERE s.draft=sqlc.arg(draft)::uuid AND s.id=sqlc.arg(upto)::bigint;

-- name: SetWikiDraftPublished :exec
UPDATE wiki_drafts SET published=greatest(published,sqlc.arg(step)::bigint),revision=sqlc.arg(revision)::int WHERE id=sqlc.arg(draft)::uuid;

-- name: SeeWikiDraft :exec
-- A number that belongs to someone else stays theirs.
INSERT INTO wiki_draft_people(draft,client,person_id,place) VALUES(sqlc.arg(draft)::uuid,sqlc.arg(client)::bigint,sqlc.arg(actor)::uuid,sqlc.arg(place)::text)
ON CONFLICT(draft,client) DO UPDATE SET place=excluded.place,seen_at=now() WHERE wiki_draft_people.person_id=excluded.person_id;

-- name: LeaveWikiDraft :exec
DELETE FROM wiki_draft_people WHERE draft=sqlc.arg(draft)::uuid AND (client=sqlc.arg(client)::bigint AND person_id=sqlc.arg(actor)::uuid OR seen_at<now()-interval '1 hour');

-- name: WikiDraftPeople :many
SELECT x.client,x.person_id,p.name,x.place FROM wiki_draft_people x JOIN people p ON p.id=x.person_id WHERE x.draft=sqlc.arg(draft)::uuid AND x.seen_at>now()-interval '45 seconds' ORDER BY p.name,x.client;

-- name: DeleteWikiDraft :exec
DELETE FROM wiki_drafts WHERE id=sqlc.arg(draft)::uuid;

-- name: WikiDraftWaiting :one
-- Whether a shared draft says something that is not published. Only for people who can open it.
SELECT EXISTS(SELECT 1 FROM wiki_drafts d JOIN wiki_draft_steps s ON s.draft=d.id AND s.id>d.published
 JOIN wiki_pages w ON w.id=d.page_id AND w.deleted_at IS NULL AND (w.private_to IS NULL OR w.private_to=sqlc.arg(actor)::uuid)
 JOIN person_roles m ON m.person_id=sqlc.arg(actor)::uuid AND can(m.person_id,'wiki.write')
 WHERE d.page_id=sqlc.arg(page_id)::uuid)::boolean;

-- name: TextFiles :many
-- Files named in text, wherever the text is: the person's own draft, or a file linked to a place they can open.
SELECT f.id,f.file_name,f.size_bytes,f.created_at,u.name AS uploader,f.media_type,f.sha256,coalesce(f.modified_ms,0)::bigint AS modified_ms,EXISTS(SELECT 1 FROM missing_files x WHERE x.id=f.id)::boolean AS missing
FROM files f JOIN people u ON u.id=f.uploaded_by
WHERE f.id=ANY(sqlc.arg(ids)::uuid[]) AND file_usable(sqlc.arg(actor)::uuid,f.id);
