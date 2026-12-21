-- name: PilotConnections :many
SELECT c.*,connection_can(c.id,sqlc.arg(actor)::uuid) AS allowed,
 ARRAY(SELECT a.role FROM pilot_connection_access a WHERE a.connection_id=c.id AND a.role IS NOT NULL ORDER BY a.role)::text[] AS access_roles,
 ARRAY(SELECT a.person_id FROM pilot_connection_access a WHERE a.connection_id=c.id AND a.person_id IS NOT NULL ORDER BY a.person_id)::uuid[] AS access_people,
 ARRAY(SELECT p.key FROM pilot_connection_projects l JOIN projects p ON p.id=l.project_id WHERE l.connection_id=c.id ORDER BY p.key)::text[] AS project_keys,
 coalesce((SELECT a.sealed_token FROM pilot_connection_accounts a WHERE a.connection_id=c.id AND a.person_id=sqlc.arg(actor)::uuid),'')::bytea AS sealed_token,
 -- The roles each tool is kept to. A tool that is not named here is for everyone who may use the service.
 coalesce((SELECT jsonb_object_agg(r.tool,r.roles) FROM (SELECT a.tool,jsonb_agg(a.role ORDER BY a.role) AS roles FROM pilot_connection_tool_access a WHERE a.connection_id=c.id GROUP BY a.tool) r),'{}')::jsonb AS tool_roles,
 ARRAY(SELECT t->>'name' FROM jsonb_array_elements(c.tools) t WHERE connection_tool_can(c.id,t->>'name',sqlc.arg(actor)::uuid))::text[] AS usable_tools
FROM pilot_connections c ORDER BY c.created_at,c.id;

-- name: PilotConnection :one
SELECT * FROM pilot_connections WHERE id=sqlc.arg(id)::uuid;

-- name: AddPilotConnection :one
INSERT INTO pilot_connections(id,name,url,sign_in,sealed_headers,own_form,sealed_app,scopes,authorize_url,token_url)
VALUES(sqlc.arg(id)::uuid,sqlc.arg(name)::text,sqlc.arg(url)::text,sqlc.arg(sign_in)::text,sqlc.narg(sealed_headers)::bytea,sqlc.arg(own_form)::jsonb,sqlc.narg(sealed_app)::bytea,
 sqlc.arg(scopes)::text,sqlc.arg(authorize_url)::text,sqlc.arg(token_url)::text) RETURNING id;

-- name: ClearPilotConnectionAccess :exec
DELETE FROM pilot_connection_access WHERE connection_id=sqlc.arg(connection_id)::uuid;

-- name: AddPilotConnectionAccess :exec
INSERT INTO pilot_connection_access(connection_id,role,person_id)
SELECT c.id,r.id,NULL::uuid FROM pilot_connections c JOIN roles r ON r.kind='instance' AND r.id=ANY(sqlc.arg(roles)::text[]) WHERE c.id=sqlc.arg(connection_id)::uuid
UNION ALL SELECT c.id,NULL,m.person_id FROM pilot_connections c CROSS JOIN members m JOIN people p ON p.id=m.person_id AND p.deleted_at IS NULL
 WHERE c.id=sqlc.arg(connection_id)::uuid AND m.person_id=ANY(sqlc.arg(people)::uuid[]);

-- name: PilotConnectionChoices :many
SELECT 'role'::text AS kind,r.id::text AS id,r.name::text AS name FROM roles r WHERE r.kind='instance' AND r.id<>'root'
UNION ALL SELECT 'person',p.id::text,coalesce(nullif(p.name,''),p.email) FROM members m JOIN people p ON p.id=m.person_id AND p.deleted_at IS NULL AND p.active ORDER BY 1 DESC,3,2;

-- name: PilotConnectionAllowed :one
SELECT connection_can(sqlc.arg(id)::uuid,sqlc.arg(actor)::uuid);

-- name: ChangePilotConnection :execrows
-- A service keeps its address and its kind of sign-in, so a saved key can never go somewhere else.
UPDATE pilot_connections SET name=sqlc.arg(name)::text,enabled=sqlc.arg(enabled)::boolean,for_everyone=sqlc.arg(for_everyone)::boolean AND sign_in NOT IN ('personal','own_key'),
 all_projects=sqlc.arg(all_projects)::boolean,
 sealed_key=CASE WHEN sqlc.narg(sealed_headers)::bytea IS NULL THEN sealed_key END,sealed_headers=coalesce(sqlc.narg(sealed_headers)::bytea,sealed_headers),
 sealed_app=coalesce(sqlc.narg(sealed_app)::bytea,sealed_app),scopes=sqlc.arg(scopes)::text
WHERE id=sqlc.arg(id)::uuid;

-- name: ClearPilotConnectionProjects :exec
DELETE FROM pilot_connection_projects WHERE connection_id=sqlc.arg(connection_id)::uuid;

-- name: AddPilotConnectionProjects :execrows
INSERT INTO pilot_connection_projects(connection_id,project_id) SELECT c.id,p.id FROM pilot_connections c CROSS JOIN projects p
WHERE c.id=sqlc.arg(connection_id)::uuid AND p.key=ANY(sqlc.arg(keys)::text[]);

-- name: SavePilotConnectionTools :execrows
UPDATE pilot_connections SET tools=sqlc.arg(tools)::jsonb,loaded_at=CASE WHEN sqlc.arg(loaded)::boolean THEN now() ELSE loaded_at END
WHERE id=sqlc.arg(id)::uuid AND tools=sqlc.arg(before)::jsonb;

-- name: SavePilotConnectionApp :exec
UPDATE pilot_connections SET sealed_app=sqlc.arg(sealed_app)::bytea WHERE id=sqlc.arg(id)::uuid;

-- name: RemovePilotConnection :execrows
DELETE FROM pilot_connections WHERE id=sqlc.arg(id)::uuid;

-- name: AddPilotConnectionState :exec
WITH old AS (DELETE FROM pilot_connection_states WHERE expires_at<now())
INSERT INTO pilot_connection_states(state_hash,connection_id,person_id,sealed) VALUES(sqlc.arg(state_hash)::bytea,sqlc.arg(connection_id)::uuid,sqlc.arg(person_id)::uuid,sqlc.arg(sealed)::bytea);

-- name: UsePilotConnectionState :one
DELETE FROM pilot_connection_states WHERE state_hash=sqlc.arg(state_hash)::bytea AND person_id=sqlc.arg(person_id)::uuid AND expires_at>now() RETURNING connection_id,sealed;

-- name: SavePilotConnectionAccount :exec
INSERT INTO pilot_connection_accounts(connection_id,person_id,sealed_token) VALUES(sqlc.arg(connection_id)::uuid,sqlc.arg(person_id)::uuid,sqlc.arg(sealed_token)::bytea)
ON CONFLICT(connection_id,person_id) DO UPDATE SET sealed_token=excluded.sealed_token,created_at=now();

-- name: RenewPilotConnectionAccount :execrows
-- Only while nobody disconnected or signed in again meanwhile.
UPDATE pilot_connection_accounts SET sealed_token=sqlc.arg(sealed_token)::bytea WHERE connection_id=sqlc.arg(connection_id)::uuid AND person_id=sqlc.arg(person_id)::uuid AND sealed_token=sqlc.arg(before)::bytea;

-- name: RemovePilotConnectionAccount :exec
DELETE FROM pilot_connection_accounts WHERE connection_id=sqlc.arg(connection_id)::uuid AND person_id=sqlc.arg(person_id)::uuid;

-- name: PilotConnectionAccount :one
SELECT sealed_token FROM pilot_connection_accounts WHERE connection_id=sqlc.arg(connection_id)::uuid AND person_id=sqlc.arg(person_id)::uuid;

-- name: ClearPilotConnectionToolAccess :exec
DELETE FROM pilot_connection_tool_access WHERE connection_id=sqlc.arg(connection_id)::uuid AND tool=sqlc.arg(tool)::text;

-- name: AddPilotConnectionToolAccess :execrows
INSERT INTO pilot_connection_tool_access(connection_id,tool,role)
SELECT sqlc.arg(connection_id)::uuid,sqlc.arg(tool)::text,r.id FROM roles r WHERE r.kind='instance' AND r.id<>'root' AND r.id=ANY(sqlc.arg(roles)::text[]);

-- name: SealedPilotConnections :many
SELECT id,name,sealed_key,sealed_app,sealed_headers FROM pilot_connections ORDER BY name;

-- name: SealedPilotAccounts :many
SELECT connection_id,person_id,sealed_token FROM pilot_connection_accounts;
