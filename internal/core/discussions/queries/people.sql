-- The authors and members as their provider knows them. Such an account is no account of kam: only a verified link
-- gives it its person, and reading rights rest on that.

-- name: UpsertDiscussionPeople :exec
-- An account is made the first time it is seen. A name the provider did not give leaves the one that is there.
INSERT INTO discussion_people(source,workspace,key,kind,name)
SELECT sqlc.arg(provider)::text,x.workspace,x.key,x.kind,CASE WHEN x.name='' THEN x.key ELSE x.name END
FROM (SELECT unnest(sqlc.arg(workspaces)::text[]) AS workspace,unnest(sqlc.arg(keys)::text[]) AS key,
 unnest(sqlc.arg(kinds)::text[]) AS kind,unnest(sqlc.arg(names)::text[]) AS name) x
ON CONFLICT(source,workspace,key) DO UPDATE SET kind=excluded.kind,
 name=CASE WHEN excluded.name=excluded.key THEN discussion_people.name ELSE excluded.name END;

-- name: SetDiscussionPersonOwner :exec
-- The account is this person's from now on, and for its earlier messages too.
INSERT INTO discussion_people(source,workspace,key,kind,name,person_id)
VALUES (sqlc.arg(provider)::text,sqlc.arg(workspace)::text,sqlc.arg(key)::text,sqlc.arg(kind)::text,
 CASE WHEN sqlc.arg(name)::text='' THEN sqlc.arg(key)::text ELSE sqlc.arg(name)::text END,sqlc.arg(person_id)::uuid)
ON CONFLICT(source,workspace,key) DO UPDATE SET person_id=excluded.person_id,person_name=NULL,
 name=CASE WHEN excluded.name=excluded.key THEN discussion_people.name ELSE excluded.name END;

-- name: UnsetDiscussionPersonOwner :exec
-- The account keeps the name its person had in kam, so their messages still say who wrote them.
UPDATE discussion_people d SET person_name=coalesce((SELECT u.name FROM people u WHERE u.id=d.person_id),d.person_name),person_id=NULL
WHERE d.source=sqlc.arg(provider)::text AND d.workspace=sqlc.arg(workspace)::text AND d.key=sqlc.arg(key)::text;

-- name: UnsetOtherAccountsOfPerson :exec
-- A person has one account in a workspace of a provider: linking another one ends the link of the one before. Their
-- account in a workspace that was replaced stays theirs, so they go on reading its archived channels.
UPDATE discussion_people d SET person_name=(SELECT u.name FROM people u WHERE u.id=d.person_id),person_id=NULL
WHERE d.source=sqlc.arg(provider)::text AND d.person_id=sqlc.arg(person_id)::uuid
 AND d.workspace=sqlc.arg(workspace)::text AND d.key<>sqlc.arg(key)::text;

-- name: UnsetAccountsOfPerson :exec
UPDATE discussion_people d SET person_name=(SELECT u.name FROM people u WHERE u.id=d.person_id),person_id=NULL
WHERE d.person_id=sqlc.arg(person_id)::uuid;

-- name: HasLinkedAccount :one
SELECT EXISTS(SELECT 1 FROM discussion_people WHERE person_id=sqlc.arg(person_id)::uuid)::boolean;

-- name: GetPersonName :one
SELECT name FROM people WHERE id=sqlc.arg(person_id)::uuid;
