-- name: SetCalendarLink :exec
-- A new link ends the old one.
INSERT INTO calendar_links(person_id,token_hash) VALUES(sqlc.arg(person)::uuid,sqlc.arg(token_hash)::bytea)
ON CONFLICT(person_id) DO UPDATE SET token_hash=excluded.token_hash,created_at=now(),used_at=NULL;

-- name: CalendarLink :one
SELECT created_at,used_at FROM calendar_links WHERE person_id=sqlc.arg(person)::uuid;

-- name: RemoveCalendarLink :exec
DELETE FROM calendar_links WHERE person_id=sqlc.arg(person)::uuid;

-- name: CalendarPerson :one
-- Only while the person is active and calendar links are on in this kam.
WITH noted AS (UPDATE calendar_links SET used_at=now() WHERE token_hash=sqlc.arg(token_hash)::bytea AND (used_at IS NULL OR used_at<now()-interval '10 minutes'))
SELECT p.id FROM calendar_links l JOIN people p ON p.id=l.person_id AND p.active JOIN person_roles m ON m.person_id=p.id
CROSS JOIN instance_settings s WHERE l.token_hash=sqlc.arg(token_hash)::bytea AND s.calendar_links;

-- name: CalendarItems :many
-- Open work that this person is assigned to, where they can still read the project.
SELECT w.id,p.key AS project_key,p.name AS project_name,w.number,w.title,s.name AS state,w.priority,w.due_date::date AS due_date
FROM work_items w JOIN projects p ON p.id=w.project_id JOIN project_states s ON s.id=w.state_id JOIN item_assignees a ON a.item_id=w.id AND a.person_id=sqlc.arg(actor)::uuid
WHERE w.due_date IS NOT NULL AND w.archived_at IS NULL AND p.archived_at IS NULL AND s.state_group NOT IN ('completed','cancelled')
 AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false)
ORDER BY w.due_date,p.key,w.number LIMIT 1000;

-- name: CalendarCycles :many
-- Of the projects this person is a member of, not of everything that an admin could open.
SELECT c.id,p.key AS project_key,p.name AS project_name,c.name,c.starts_on,c.ends_on
FROM cycles c JOIN projects p ON p.id=c.project_id JOIN project_members m ON m.project_id=p.id AND m.person_id=sqlc.arg(actor)::uuid
WHERE p.archived_at IS NULL AND c.ends_on>=(now()-interval '31 days')::date
 AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false)
ORDER BY c.starts_on,p.key,c.name LIMIT 500;
