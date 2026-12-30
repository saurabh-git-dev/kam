-- name: MemoryOn :one
-- Pilot remembers for a person when the team and the person both let it, and their role lets them use Pilot and
-- memories.
SELECT (coalesce((SELECT memory FROM pilot_settings),true) AND p.pilot_memory AND can(p.id,'pilot.use') AND can(p.id,'memories.write'))::boolean AS remembers,
 p.pilot_memory AS mine,coalesce((SELECT memory FROM pilot_settings),true)::boolean AS team
FROM people p WHERE p.id=sqlc.arg(actor)::uuid;

-- name: SetOwnMemory :exec
UPDATE people SET pilot_memory=sqlc.arg(remember)::boolean WHERE id=sqlc.arg(actor)::uuid;

-- name: Memories :many
-- A person's memories that they can still read, most recently used first, all of them or those that match words.
-- One from a project the person can no longer read is skipped.
SELECT m.id,m.text,m.surface,m.source,m.session_id,m.created_at,m.used_at,coalesce(p.key||'-'||w.number,'')::text AS item,
 ARRAY(SELECT x.key FROM projects x WHERE x.id=ANY(m.projects) ORDER BY x.key)::text[] AS project_keys
FROM pilot_memories m LEFT JOIN work_items w ON w.id=m.item_id LEFT JOIN projects p ON p.id=w.project_id
WHERE m.person_id=sqlc.arg(actor)::uuid
 AND NOT EXISTS(SELECT 1 FROM unnest(m.projects) x(id) WHERE NOT coalesce(project_can(x.id,m.person_id,'project.read',false),false))
 AND (sqlc.arg(query)::text='' OR to_tsvector('english',m.text) @@ websearch_to_tsquery('english',sqlc.arg(query)::text))
ORDER BY m.used_at DESC LIMIT sqlc.arg(max)::integer;

-- name: CountMemories :one
SELECT count(*)::integer FROM pilot_memories WHERE person_id=sqlc.arg(actor)::uuid;

-- name: UsedMemories :exec
UPDATE pilot_memories SET used_at=now() WHERE id=ANY(sqlc.arg(ids)::uuid[]) AND person_id=sqlc.arg(actor)::uuid;

-- name: SaveMemory :one
-- A new memory, with the project it is about by key, or the work item by key and its project. Past the team's limit,
-- the least recently used go.
WITH item AS (SELECT w.id,w.project_id FROM work_items w JOIN projects p ON p.id=w.project_id
  WHERE p.key||'-'||w.number=upper(sqlc.arg(item_key)::text) AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false)),
added AS (INSERT INTO pilot_memories(person_id,text,projects,item_id,surface,source,session_id)
 SELECT sqlc.arg(actor)::uuid,sqlc.arg(text)::text,
  ARRAY(SELECT p.id FROM projects p WHERE (upper(p.key)=upper(sqlc.arg(project_key)::text) OR p.id IN (SELECT project_id FROM item))
   AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false)),
  (SELECT id FROM item),sqlc.arg(surface)::text,sqlc.narg(source)::jsonb,sqlc.narg(session_id)::uuid
 RETURNING id),
gone AS (DELETE FROM pilot_memories WHERE id IN (SELECT id FROM pilot_memories WHERE person_id=sqlc.arg(actor)::uuid
  ORDER BY used_at DESC OFFSET greatest(coalesce((SELECT memory_limit FROM pilot_settings),200)-1,0)))
SELECT id FROM added;

-- name: ReplaceMemory :execrows
UPDATE pilot_memories SET text=sqlc.arg(text)::text,used_at=now() WHERE id=sqlc.arg(id)::uuid AND person_id=sqlc.arg(actor)::uuid;

-- name: DeleteMemory :one
-- Gives the memory back, so that it can be put back.
DELETE FROM pilot_memories WHERE id=sqlc.arg(id)::uuid AND person_id=sqlc.arg(actor)::uuid RETURNING text;

-- name: DeleteAllMemories :exec
DELETE FROM pilot_memories WHERE person_id=sqlc.arg(actor)::uuid;
