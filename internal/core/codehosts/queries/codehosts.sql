-- name: CodeHosts :many
-- The hosts an admin connected with an account. Those reached through an app are AppHosts.
SELECT id,kind,name,address,login,encrypted_token,encrypted_secret,last_rejected_at,app
FROM code_hosts WHERE NOT app ORDER BY lower(name),id;

-- name: CodeHost :one
SELECT id,kind,name,address,login,encrypted_token,encrypted_secret,last_rejected_at,app
FROM code_hosts WHERE id=$1 AND NOT app;

-- name: AppHosts :many
-- The hosts reached through an app that their integration keeps, such as GitHub through its App.
SELECT id,kind,name,address,login,encrypted_token,encrypted_secret,last_rejected_at,app
FROM code_hosts WHERE app ORDER BY lower(name),id;

-- name: AddCodeHost :exec
INSERT INTO code_hosts(id,kind,name,address,login,encrypted_token,encrypted_secret) VALUES ($1,$2,$3,$4,$5,$6,$7);

-- A host reached through an app is its integration's to change.
-- name: RenewCodeHostToken :execrows
UPDATE code_hosts SET login=$2,encrypted_token=$3 WHERE id=$1 AND NOT app;

-- name: RenameCodeHost :execrows
UPDATE code_hosts SET name=$2 WHERE id=$1 AND NOT app;

-- name: RemoveCodeHost :one
DELETE FROM code_hosts WHERE id=$1 AND NOT app RETURNING name;

-- name: RejectCodeHostEvent :exec
UPDATE code_hosts SET last_rejected_at=now() WHERE id=$1 AND (last_rejected_at IS NULL OR last_rejected_at<now()-interval '10 seconds');

-- name: CodeHostRepositories :many
-- The repositories that have a webhook, and how many projects list each.
SELECT r.host_id,r.repository_id,r.hook_id,r.name,r.last_event,r.last_event_at,
 (SELECT count(*) FROM project_repositories pr WHERE pr.host_id=r.host_id AND pr.repository_id=r.repository_id)::bigint AS projects
FROM code_host_repositories r JOIN code_hosts h ON h.id=r.host_id ORDER BY lower(r.name),r.repository_id;

-- name: CodeHostRepository :one
SELECT repository_id,name,hook_id,own_secret FROM code_host_repositories WHERE host_id=$1 AND repository_id=$2;

-- Webhooks that still share the secret of their host.
-- name: SharedSecretCodeHostRepositories :many
SELECT host_id,repository_id,hook_id FROM code_host_repositories WHERE NOT own_secret ORDER BY host_id,repository_id LIMIT 200;

-- name: MoveCodeHostHook :execrows
UPDATE code_host_repositories SET hook_id=sqlc.arg(new_hook_id)::bigint,own_secret=true
WHERE host_id=$1 AND repository_id=$2 AND hook_id=sqlc.arg(old_hook_id)::bigint AND NOT own_secret;

-- A delivery that was read before gives no row.
-- name: RecordCodeHostDelivery :execrows
INSERT INTO code_host_deliveries(host_id,delivery) VALUES ($1,$2) ON CONFLICT DO NOTHING;

-- name: ForgetCodeHostDeliveries :exec
DELETE FROM code_host_deliveries WHERE received_at<now()-interval '7 days';

-- name: SaveCodeHostRepository :exec
INSERT INTO code_host_repositories(host_id,repository_id,name,hook_id) VALUES ($1,$2,$3,$4)
ON CONFLICT(host_id,repository_id) DO UPDATE SET name=excluded.name;

-- name: RemoveCodeHostRepository :exec
DELETE FROM code_host_repositories WHERE host_id=$1 AND repository_id=$2;

-- name: NoteCodeHostEvent :exec
UPDATE code_host_repositories SET last_event=$3,last_event_at=now(),name=$4 WHERE host_id=$1 AND repository_id=$2;

-- name: CodeHostAccounts :many
SELECT a.host_id,a.login,a.encrypted_token FROM code_host_accounts a JOIN code_hosts h ON h.id=a.host_id
WHERE a.person_id=$1;

-- name: SaveCodeHostAccount :exec
INSERT INTO code_host_accounts(host_id,person_id,login,encrypted_token) VALUES ($1,$2,$3,$4)
ON CONFLICT(host_id,person_id) DO UPDATE SET login=excluded.login,encrypted_token=excluded.encrypted_token;

-- name: RemoveCodeHostAccount :exec
DELETE FROM code_host_accounts WHERE host_id=$1 AND person_id=$2;

-- The caller must still check each repository with the account of the person who looks. Hosts reached through an
-- app are read apart.
-- name: ItemCodeLinks :many
SELECT h.id AS host_id,g.repository_id,g.number::bigint AS number,g.kind,g.title,g.state
FROM item_code_links l JOIN code_host_objects g ON g.id=l.object_id AND g.number IS NOT NULL
JOIN code_hosts h ON h.id::text=g.host AND NOT h.app
JOIN work_items w ON w.id=l.item_id JOIN projects p ON p.id=w.project_id
WHERE p.key=sqlc.arg(key)::text AND w.id=sqlc.arg(item_id)::uuid
 AND NOT l.dismissed AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read')
ORDER BY g.source_updated_at DESC,g.repository_id,g.number;

-- name: BoardCodeLinks :many
SELECT l.item_id,h.id AS host_id,g.repository_id,g.number::bigint AS number,g.kind,g.title,g.state
FROM item_code_links l JOIN code_host_objects g ON g.id=l.object_id AND g.number IS NOT NULL
JOIN code_hosts h ON h.id::text=g.host AND NOT h.app
JOIN work_items w ON w.id=l.item_id JOIN projects p ON p.id=w.project_id
WHERE p.key=sqlc.arg(key)::text
 AND NOT l.dismissed AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read')
ORDER BY g.source_updated_at DESC,g.repository_id,g.number;

-- name: ItemCodeActivity :many
-- The history of links, which the items area writes. What the host did by itself is done by its bot.
SELECT a.id,a.at,(a.new_value<>'unlinked')::boolean AS linked,(a.via='mention' OR a.new_value='completed')::boolean AS automatic,
 (a.new_value='completed')::boolean AS completed,g.repository_id,g.number::bigint AS number,g.kind,g.title,h.id AS host_id,
 (CASE WHEN a.via='mention' OR a.new_value='completed' THEN h.name ELSE u.name END)::text AS name,u.id::text AS person
FROM item_activities a JOIN code_host_objects g ON g.id=a.code_object_id AND g.number IS NOT NULL
JOIN code_hosts h ON h.id::text=g.host AND NOT h.app
JOIN work_items w ON w.id=a.item_id JOIN projects p ON p.id=w.project_id JOIN people u ON u.id=a.actor
WHERE a.field='code' AND p.key=sqlc.arg(key)::text
 AND w.id=sqlc.arg(item_id)::uuid AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read')
ORDER BY a.at DESC,a.id DESC;

-- name: ItemCodeRefs :many
SELECT h.id AS host_id,r.repository_id,r.kind,r.ref,r.title,l.at
FROM item_code_links l JOIN code_host_objects r ON r.id=l.object_id AND r.number IS NULL JOIN code_hosts h ON h.id::text=r.host
JOIN work_items w ON w.id=l.item_id JOIN projects p ON p.id=w.project_id
WHERE p.key=sqlc.arg(key)::text AND w.id=sqlc.arg(item_id)::uuid
 AND NOT l.dismissed AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read')
ORDER BY l.at DESC,r.kind,r.ref LIMIT 100;

-- name: AddCodeRef :exec
-- Links a branch or a commit to the items it names, in the projects whose repository links that kind by itself.
WITH object AS (
 INSERT INTO code_host_objects(host,repository_id,kind,ref,title)
 VALUES (sqlc.arg(host)::text,sqlc.arg(repository_id)::bigint,sqlc.arg(kind)::text,sqlc.arg(ref)::text,sqlc.arg(title)::text)
 ON CONFLICT(host,repository_id,kind,ref) DO UPDATE SET title=excluded.title RETURNING id
)
INSERT INTO item_code_links(item_id,object_id,source)
SELECT w.id,(SELECT id FROM object),'mention'
FROM projects p JOIN work_items w ON w.project_id=p.id
WHERE w.number=ANY(sqlc.arg(numbers)::bigint[])
 AND p.key||'-'||w.number::text=ANY(sqlc.arg(refs)::text[])
 AND EXISTS(SELECT 1 FROM project_repositories r WHERE r.project_id=p.id AND r.host=sqlc.arg(host)::text
  AND r.repository_id=sqlc.arg(repository_id)::bigint
  AND CASE sqlc.arg(kind)::text WHEN 'branch' THEN r.link_branches WHEN 'commit' THEN r.link_commits ELSE false END)
 AND p.archived_at IS NULL
ON CONFLICT DO NOTHING;

-- name: RemoveCodeBranch :exec
DELETE FROM code_host_objects WHERE host=$1 AND repository_id=$2 AND kind='branch' AND ref=$3;

-- name: DismissCodeRef :one
UPDATE item_code_links l SET dismissed=true,changed_by=sqlc.arg(actor)::uuid
FROM work_items w JOIN projects p ON p.id=w.project_id,code_host_objects r
WHERE p.key=sqlc.arg(key)::text AND w.id=sqlc.arg(item_id)::uuid
 AND project_can(p.id,sqlc.arg(actor)::uuid,'items.write') AND l.item_id=w.id AND r.id=l.object_id
 AND r.host=sqlc.arg(host_id)::uuid::text AND r.repository_id=sqlc.arg(repository_id)::bigint AND r.kind=sqlc.arg(kind)::text
 AND r.ref=sqlc.arg(ref)::text AND r.number IS NULL
RETURNING l.item_id;

-- name: SweepCodeObjects :execrows
-- What no item links to any more and no history names is forgotten. The host tells about it again when it changes.
DELETE FROM code_host_objects o WHERE NOT EXISTS(SELECT 1 FROM item_code_links l WHERE l.object_id=o.id)
 AND NOT EXISTS(SELECT 1 FROM item_activities a WHERE a.code_object_id=o.id);

-- Keeps a host from being removed while something is saved for it.
-- name: AppHost :one
-- The host of this kind that is reached through an app.
SELECT id FROM code_hosts WHERE app AND kind=$1;

-- name: HoldCodeHost :one
SELECT id FROM code_hosts WHERE id=$1 FOR KEY SHARE;

-- name: EnsureHostBots :exec
-- A host that was connected gets its bot; one reached through an app, while the app is registered.
SELECT host_bot(h.id::text) FROM code_hosts h
WHERE NOT h.app OR EXISTS(SELECT FROM code_host_sites s WHERE s.kind=h.kind);

-- name: ProjectRepositoryList :many
-- The repositories of a project, for whoever may manage them, with their host and whether they are connected. One at a
-- host reached through an app, such as GitHub, is connected while it is of the app's active installation and that
-- installation can reach it.
SELECT r.host,r.repository_id,r.name,r.added_at,
 coalesce(h.name,'')::text AS host_name,
 coalesce(h.kind,'')::text AS host_kind,
 (CASE WHEN NOT coalesce(h.app,false) THEN 'connected'
  WHEN r.unreachable_at IS NOT NULL THEN 'unreachable'
  WHEN a.installation_id IS NULL THEN 'not_installed'
  WHEN a.installation_id<>r.installation_id THEN 'earlier_installation'
  ELSE 'connected' END)::text AS state,
 r.unreachable_at,r.link_pull_requests,r.link_issues,r.link_branches,r.link_commits
FROM projects p JOIN project_repositories r ON r.project_id=p.id
LEFT JOIN code_hosts h ON h.id::text=r.host
LEFT JOIN code_host_sites a ON h.app AND a.kind=h.kind
WHERE p.key=sqlc.arg(key)::text
 AND project_can(p.id,sqlc.arg(actor)::uuid,'repositories.manage')
ORDER BY coalesce(h.app,false) DESC,lower(coalesce(h.name,'')),lower(r.name),r.repository_id;

-- name: RepositoryProject :one
-- The project whose repositories this person may change.
SELECT p.id FROM projects p WHERE p.key=sqlc.arg(key)::text
 AND project_can(p.id,sqlc.arg(actor)::uuid,'repositories.manage');

-- name: AddProjectRepository :execrows
-- Adds a repository to a project, or connects it again. For another host, its webhook must be saved first.
INSERT INTO project_repositories(project_id,host,repository_id,name,installation_id,added_by)
SELECT p.id,sqlc.arg(host)::text,sqlc.arg(repository_id)::bigint,sqlc.arg(name)::text,sqlc.narg(installation_id)::bigint,sqlc.arg(actor)::uuid
FROM projects p WHERE p.id=sqlc.arg(project_id)::uuid AND project_can(p.id,sqlc.arg(actor)::uuid,'repositories.manage')
ON CONFLICT(project_id,host,repository_id) DO UPDATE SET name=excluded.name,installation_id=excluded.installation_id,
 unreachable_at=NULL;

-- name: SetRepositoryLinking :execrows
-- Which mentions in a repository link items of the project by themselves. A switch that is not given stays.
UPDATE project_repositories r SET link_pull_requests=coalesce(sqlc.narg(link_pull_requests)::boolean,r.link_pull_requests),
 link_issues=coalesce(sqlc.narg(link_issues)::boolean,r.link_issues),
 link_branches=coalesce(sqlc.narg(link_branches)::boolean,r.link_branches),
 link_commits=coalesce(sqlc.narg(link_commits)::boolean,r.link_commits)
FROM projects p WHERE p.id=r.project_id AND p.key=sqlc.arg(key)::text AND r.host=sqlc.arg(host)::text
 AND r.repository_id=sqlc.arg(repository_id)::bigint AND project_can(p.id,sqlc.arg(actor)::uuid,'repositories.manage');

-- name: RemoveProjectRepository :one
-- Takes a repository off a project, and says how many other projects still list it.
WITH removed AS (
 DELETE FROM project_repositories r USING projects p
 WHERE p.id=r.project_id AND p.id=sqlc.arg(project_id)::uuid AND r.host=sqlc.arg(host)::text
  AND r.repository_id=sqlc.arg(repository_id)::bigint AND project_can(p.id,sqlc.arg(actor)::uuid,'repositories.manage')
 RETURNING r.project_id
)
SELECT (SELECT count(*) FROM removed)::bigint AS removed,
 (SELECT count(*) FROM project_repositories r WHERE r.host=sqlc.arg(host)::text AND r.repository_id=sqlc.arg(repository_id)::bigint
  AND r.project_id<>sqlc.arg(project_id)::uuid)::bigint AS elsewhere;

-- name: CodeHostRepositoryInProjects :one
-- How many projects list a repository of another host.
SELECT count(*) FROM project_repositories WHERE host_id=$1 AND repository_id=$2;

-- name: RepositoriesToFollow :one
-- Whether some repositories of projects at a host reached through an app are listed under another installation of
-- the app than the active one, are noted as unreachable and may be reachable again, or have no name yet.
SELECT EXISTS(SELECT 1 FROM project_repositories r JOIN projects p ON p.id=r.project_id WHERE r.host=sqlc.arg(host)::text
  AND (r.installation_id<>sqlc.arg(installation_id)::bigint OR r.unreachable_at IS NOT NULL OR r.name=''))::boolean;

-- name: FollowInstallation :one
-- Moves the repositories of projects at a host reached through an app to the app's active installation, and gives
-- them the names that the host says. Those that it can't reach are noted as unreachable, so they are not read, and those it reaches again
-- are connected again. The provider holds its app while this runs, so a later change of the installation wins.
WITH reach AS (
 SELECT unnest(sqlc.arg(reachable)::bigint[]) AS id,unnest(sqlc.arg(names)::text[]) AS name
), found AS (
 SELECT r.project_id,r.repository_id,reach.id AS reached,reach.name AS reached_name
 FROM project_repositories r JOIN projects p ON p.id=r.project_id
 LEFT JOIN reach ON reach.id=r.repository_id
 WHERE r.host=sqlc.arg(host)::text
), changed AS (
 UPDATE project_repositories r SET installation_id=sqlc.arg(installation_id)::bigint,
  unreachable_at=CASE WHEN f.reached IS NULL THEN coalesce(r.unreachable_at,now()) END,
  name=coalesce(f.reached_name,r.name)
 FROM found f
 WHERE r.project_id=f.project_id AND r.host=sqlc.arg(host)::text AND r.repository_id=f.repository_id
  AND (r.installation_id<>sqlc.arg(installation_id)::bigint OR r.unreachable_at IS NOT NULL OR r.name='' OR f.reached IS NULL)
 RETURNING r.unreachable_at
)
SELECT count(*) FILTER (WHERE unreachable_at IS NULL)::bigint AS moved,count(*) FILTER (WHERE unreachable_at IS NOT NULL)::bigint AS noted
FROM changed;
-- name: SaveGitHubItem :execrows
-- Keeps an issue or a pull request as the host says it is now. Older news never replaces newer.
INSERT INTO code_host_objects(host,repository_id,kind,ref,title,state,source_updated_at)
VALUES (sqlc.arg(host)::text,sqlc.arg(repository_id)::bigint,sqlc.arg(kind)::text,sqlc.arg(number)::bigint::text,
 sqlc.arg(title)::text,sqlc.arg(state)::text,sqlc.arg(source_updated_at)::timestamptz)
ON CONFLICT(host,repository_id,number) WHERE number IS NOT NULL DO UPDATE SET kind=excluded.kind,title=excluded.title,
 state=excluded.state,source_updated_at=excluded.source_updated_at
WHERE code_host_objects.source_updated_at IS NULL OR code_host_objects.source_updated_at<=excluded.source_updated_at;

-- name: DeleteGitHubItem :exec
DELETE FROM code_host_objects WHERE host=$1 AND repository_id=$2 AND number=sqlc.arg(number)::bigint;

-- Replaces the links that the text of an issue or a pull request makes. Manual links and dismissals stay, and so do
-- the links in projects whose repository does not link this kind by itself. Gives each item that is or was linked,
-- with linked or unlinked when that changed now.
-- name: LinkGitHubMentions :many
WITH object AS (
 SELECT o.id,o.kind FROM code_host_objects o
 WHERE o.host=sqlc.arg(host)::text AND o.repository_id=sqlc.arg(repository_id)::bigint AND o.number=sqlc.arg(number)::bigint
), linking AS (
 SELECT r.project_id FROM project_repositories r,object o
 WHERE r.host=sqlc.arg(host)::text AND r.repository_id=sqlc.arg(repository_id)::bigint AND r.unreachable_at IS NULL
  AND CASE o.kind WHEN 'pull_request' THEN r.link_pull_requests WHEN 'issue' THEN r.link_issues ELSE false END
), mentioned AS (
 SELECT w.id FROM projects p JOIN work_items w ON w.project_id=p.id
 WHERE w.number=ANY(sqlc.arg(numbers)::bigint[])
   AND p.key||'-'||w.number::text=ANY(sqlc.arg(refs)::text[])
   AND p.id IN (SELECT project_id FROM linking) AND p.archived_at IS NULL
), linked AS (
 SELECT l.item_id FROM item_code_links l WHERE l.object_id=(SELECT id FROM object)
), removed AS (
 DELETE FROM item_code_links l USING work_items w JOIN projects p ON p.id=w.project_id
 WHERE l.object_id=(SELECT id FROM object) AND w.id=l.item_id AND l.source='mention' AND NOT l.dismissed
   AND l.item_id NOT IN (SELECT id FROM mentioned) AND p.id IN (SELECT project_id FROM linking) AND p.archived_at IS NULL
 RETURNING l.item_id
), added AS (
 INSERT INTO item_code_links(item_id,object_id,source)
 SELECT id,(SELECT id FROM object),'mention' FROM mentioned
 ON CONFLICT DO NOTHING RETURNING item_id
)
SELECT p.key,w.id AS item_id,(SELECT id FROM object)::bigint AS object_id,
 (CASE WHEN w.id IN (SELECT item_id FROM added) THEN 'linked' WHEN w.id IN (SELECT item_id FROM removed) THEN 'unlinked' ELSE '' END)::text AS change
FROM projects p JOIN work_items w ON w.project_id=p.id
WHERE w.id IN (SELECT id FROM mentioned UNION SELECT item_id FROM linked);

-- name: ListItemGitHubLinks :many
SELECT g.repository_id,g.number::bigint AS number,g.kind,g.title,g.state
FROM item_code_links l JOIN code_host_objects g ON g.id=l.object_id AND g.number IS NOT NULL
JOIN work_items w ON w.id=l.item_id JOIN projects p ON p.id=w.project_id
WHERE p.key=sqlc.arg(key)::text AND w.id=sqlc.arg(item_id)::uuid AND NOT l.dismissed
 AND g.host=sqlc.arg(host)::text
 AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read')
ORDER BY g.source_updated_at DESC,g.repository_id,g.number;

-- name: CanWriteItem :one
SELECT w.id FROM work_items w JOIN projects p ON p.id=w.project_id
WHERE p.key=sqlc.arg(key)::text AND w.id=sqlc.arg(item_id)::uuid
 AND project_can(p.id,sqlc.arg(actor)::uuid,'items.write');

-- name: SaveItemGitHubLink :one
-- Links an issue or a pull request by hand. changed is false when it was linked already.
WITH target AS (
 SELECT w.id AS item_id,o.id AS object_id FROM work_items w JOIN projects p ON p.id=w.project_id,code_host_objects o
 WHERE p.key=sqlc.arg(key)::text AND w.id=sqlc.arg(item_id)::uuid
  AND project_can(p.id,sqlc.arg(actor)::uuid,'items.write')
  AND o.host=sqlc.arg(host)::text AND o.repository_id=sqlc.arg(repository_id)::bigint AND o.number=sqlc.arg(number)::bigint
), was AS (
 SELECT l.dismissed FROM item_code_links l JOIN target t USING(item_id,object_id)
)
INSERT INTO item_code_links(item_id,object_id,source,changed_by)
SELECT item_id,object_id,'manual',sqlc.arg(actor)::uuid FROM target
ON CONFLICT(item_id,object_id) DO UPDATE SET source='manual',dismissed=false,changed_by=excluded.changed_by
RETURNING item_id,object_id,coalesce((SELECT dismissed FROM was),true)::boolean AS changed;

-- name: DismissItemGitHubLink :one
-- changed is false when it was dismissed already.
WITH was AS (
 SELECT l.item_id,l.object_id,l.dismissed FROM item_code_links l JOIN code_host_objects o ON o.id=l.object_id
 JOIN work_items w ON w.id=l.item_id JOIN projects p ON p.id=w.project_id
 WHERE p.key=sqlc.arg(key)::text AND w.id=sqlc.arg(item_id)::uuid
  AND project_can(p.id,sqlc.arg(actor)::uuid,'items.write')
  AND o.host=sqlc.arg(host)::text AND o.repository_id=sqlc.arg(repository_id)::bigint AND o.number=sqlc.arg(number)::bigint
)
UPDATE item_code_links l SET dismissed=true,changed_by=sqlc.arg(actor)::uuid FROM was
WHERE l.item_id=was.item_id AND l.object_id=was.object_id
RETURNING l.item_id,l.object_id,(NOT was.dismissed)::boolean AS changed;

-- name: ListItemGitHubActivity :many
-- The history of links, which the items area writes. What a host did by itself is done by its bot.
SELECT a.id,a.at,(a.new_value<>'unlinked')::boolean AS linked,(a.via='mention' OR a.new_value='completed')::boolean AS automatic,
 (a.new_value='completed')::boolean AS completed,g.repository_id,g.number::bigint AS number,g.kind,g.title,u.name,u.id::text AS person
FROM item_activities a JOIN code_host_objects g ON g.id=a.code_object_id AND g.number IS NOT NULL
JOIN work_items w ON w.id=a.item_id JOIN projects p ON p.id=w.project_id JOIN people u ON u.id=a.actor
WHERE a.field='code' AND g.host=sqlc.arg(host)::text AND p.key=sqlc.arg(key)::text
 AND w.id=sqlc.arg(item_id)::uuid AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read')
ORDER BY a.at DESC,a.id DESC;

-- name: BoardGitHubLinks :many
SELECT l.item_id,g.repository_id,g.number::bigint AS number,g.kind,g.title,g.state
FROM item_code_links l JOIN code_host_objects g ON g.id=l.object_id AND g.number IS NOT NULL
JOIN work_items w ON w.id=l.item_id JOIN projects p ON p.id=w.project_id
WHERE g.host=sqlc.arg(host)::text AND p.key=sqlc.arg(key)::text
 AND NOT l.dismissed AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read')
ORDER BY g.source_updated_at DESC,g.repository_id,g.number;
-- name: ItemMergeRule :one
-- The bot of the host completes the item, so the rule works only while that bot may change items in the project.
-- bot is the bot of a linked host that may not yet, with its address, for the project's managers to add.
SELECT u.name,EXISTS(SELECT 1 FROM item_code_links l JOIN code_host_objects o ON o.id=l.object_id JOIN bots b ON b.connection=o.host AND b.retired_at IS NULL
  WHERE l.item_id=w.id AND NOT l.dismissed AND project_allows(p.id,b.person_id,'items.write'))::boolean AS works,
 coalesce(missing.name,'')::text AS bot,coalesce(missing.email,'')::text AS bot_email
FROM item_merge_rules r JOIN people u ON u.id=r.set_by JOIN work_items w ON w.id=r.item_id JOIN projects p ON p.id=w.project_id
LEFT JOIN LATERAL (SELECT x.name,x.email FROM item_code_links l JOIN code_host_objects o ON o.id=l.object_id
  JOIN bots b ON b.connection=o.host AND b.retired_at IS NULL JOIN people x ON x.id=b.person_id
  WHERE l.item_id=w.id AND NOT l.dismissed AND NOT project_allows(p.id,b.person_id,'items.write') ORDER BY x.name,x.id LIMIT 1) missing ON true
WHERE p.key=sqlc.arg(key)::text AND w.id=sqlc.arg(item_id)::uuid
 AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read');

-- name: SetMergeRule :one
INSERT INTO item_merge_rules(item_id,set_by)
SELECT w.id,sqlc.arg(actor)::uuid FROM work_items w JOIN projects p ON p.id=w.project_id
WHERE p.key=sqlc.arg(key)::text AND w.id=sqlc.arg(item_id)::uuid
 AND project_can(p.id,sqlc.arg(actor)::uuid,'items.write')
ON CONFLICT(item_id) DO UPDATE SET set_by=excluded.set_by RETURNING item_id;

-- name: RemoveMergeRule :exec
DELETE FROM item_merge_rules r USING work_items w,projects p
WHERE w.id=r.item_id AND p.id=w.project_id AND p.key=sqlc.arg(key)::text AND w.id=sqlc.arg(item_id)::uuid
 AND project_can(p.id,sqlc.arg(actor)::uuid,'items.write');

-- name: CodeSubjectState :one
SELECT state FROM code_host_objects WHERE host=$1 AND repository_id=$2 AND number=sqlc.arg(number)::bigint FOR UPDATE;

-- name: CodeSubjectID :one
SELECT id FROM code_host_objects WHERE host=$1 AND repository_id=$2 AND number=sqlc.arg(number)::bigint;

-- name: HoldMergeRules :many
-- Two pull requests of one item that are merged at the same moment must not both see the other one open. So the rules
-- are locked first, and ItemsToComplete looks after that.
SELECT r.item_id FROM item_merge_rules r JOIN item_code_links l ON l.item_id=r.item_id JOIN code_host_objects o ON o.id=l.object_id
WHERE o.host=$1 AND o.repository_id=$2 AND o.number=sqlc.arg(number)::bigint AND NOT l.dismissed
ORDER BY r.item_id FOR UPDATE OF r;

-- name: ItemsToComplete :many
-- The bot of the host completes them, with its own role in the project.
SELECT w.id,p.key,r.set_by,done.id AS state_id,project_can(p.id,sqlc.arg(bot)::uuid,'comments.write')::boolean AS comments
FROM item_merge_rules r JOIN work_items w ON w.id=r.item_id AND w.archived_at IS NULL JOIN projects p ON p.id=w.project_id
JOIN project_states s ON s.id=w.state_id AND s.state_group NOT IN ('completed','cancelled')
CROSS JOIN LATERAL (SELECT x.id FROM project_states x WHERE x.project_id=p.id AND x.state_group='completed' ORDER BY x.position,x.id LIMIT 1) done
WHERE w.id=ANY(sqlc.arg(item_ids)::uuid[]) AND project_can(p.id,sqlc.arg(bot)::uuid,'items.write')
 AND NOT EXISTS(SELECT 1 FROM item_code_links l JOIN code_host_objects g ON g.id=l.object_id
  WHERE l.item_id=w.id AND NOT l.dismissed AND g.kind='pull_request' AND g.state IN ('open','draft'))
ORDER BY p.key,w.number;

-- name: MarkMergeSource :exec
SELECT set_config('app.via','merge',true);

-- name: NoteMergeHeld :exec
SELECT note_merge_held(sqlc.arg(item_id)::uuid,sqlc.arg(actor)::uuid,sqlc.arg(bot)::uuid);

-- name: HostBot :one
-- The bot of a host, made the first time. It does what the host does by itself, such as completing an item.
SELECT host_bot(sqlc.arg(host)::text)::uuid AS person_id;


