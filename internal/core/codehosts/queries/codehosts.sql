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
SELECT h.id AS host_id,g.repository_id,g.number,g.kind,g.title,g.state
FROM item_code_links l JOIN code_host_items g USING(host,repository_id,number) JOIN code_hosts h ON h.id::text=g.host AND NOT h.app
JOIN work_items w ON w.id=l.item_id JOIN projects p ON p.id=w.project_id
WHERE p.key=sqlc.arg(key)::text AND w.id=sqlc.arg(item_id)::uuid
 AND NOT l.dismissed AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read')
ORDER BY g.source_updated_at DESC,g.repository_id,g.number;

-- name: BoardCodeLinks :many
SELECT l.item_id,h.id AS host_id,g.repository_id,g.number,g.kind,g.title,g.state
FROM item_code_links l JOIN code_host_items g USING(host,repository_id,number) JOIN code_hosts h ON h.id::text=g.host AND NOT h.app
JOIN work_items w ON w.id=l.item_id JOIN projects p ON p.id=w.project_id
WHERE p.key=sqlc.arg(key)::text
 AND NOT l.dismissed AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read')
ORDER BY g.source_updated_at DESC,g.repository_id,g.number;

-- name: ItemCodeActivity :many
SELECT a.id,a.at,a.linked,a.automatic,a.completed,a.repository_id,a.number,g.kind,h.id AS host_id,
 CASE WHEN a.automatic THEN h.name ELSE coalesce(u.name,'Unknown person') END::text AS name,
 coalesce(CASE WHEN a.automatic THEN b.person_id ELSE u.id END::text,'')::text AS person
FROM item_code_activity a JOIN code_host_items g USING(host,repository_id,number) JOIN code_hosts h ON h.id::text=g.host AND NOT h.app
JOIN work_items w ON w.id=a.item_id JOIN projects p ON p.id=w.project_id
LEFT JOIN people u ON u.id=a.actor
LEFT JOIN code_host_bots b ON b.host=a.host AND b.retired_at IS NULL
WHERE p.key=sqlc.arg(key)::text
 AND w.id=sqlc.arg(item_id)::uuid AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read')
ORDER BY a.at DESC,a.id DESC;

-- name: ItemCodeRefs :many
SELECT r.host_id,r.repository_id,r.kind,r.ref,r.title,r.at FROM item_code_refs r
JOIN work_items w ON w.id=r.item_id JOIN projects p ON p.id=w.project_id
WHERE p.key=sqlc.arg(key)::text AND w.id=sqlc.arg(item_id)::uuid
 AND NOT r.dismissed AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read')
ORDER BY r.at DESC,r.kind,r.ref LIMIT 100;

-- name: AddCodeRef :exec
INSERT INTO item_code_refs(item_id,host_id,repository_id,kind,ref,title)
SELECT w.id,sqlc.arg(host_id)::uuid,sqlc.arg(repository_id)::bigint,sqlc.arg(kind)::text,sqlc.arg(ref)::text,sqlc.arg(title)::text
FROM projects p JOIN work_items w ON w.project_id=p.id
WHERE w.number=ANY(sqlc.arg(numbers)::bigint[])
 AND p.key||'-'||w.number::text=ANY(sqlc.arg(refs)::text[])
 AND EXISTS(SELECT 1 FROM project_repositories r WHERE r.project_id=p.id AND r.host_id=sqlc.arg(host_id)::uuid
  AND r.repository_id=sqlc.arg(repository_id)::bigint) AND p.archived_at IS NULL
ON CONFLICT DO NOTHING;

-- name: RemoveCodeBranch :exec
DELETE FROM item_code_refs WHERE host_id=$1 AND repository_id=$2 AND kind='branch' AND ref=$3;

-- name: DismissCodeRef :one
UPDATE item_code_refs r SET dismissed=true FROM work_items w JOIN projects p ON p.id=w.project_id
WHERE p.key=sqlc.arg(key)::text AND w.id=sqlc.arg(item_id)::uuid
 AND project_can(p.id,sqlc.arg(actor)::uuid,'items.write') AND r.item_id=w.id AND r.host_id=sqlc.arg(host_id)::uuid
 AND r.repository_id=sqlc.arg(repository_id)::bigint AND r.kind=sqlc.arg(kind)::text AND r.ref=sqlc.arg(ref)::text
RETURNING r.item_id;

-- Keeps a host from being removed while something is saved for it.
-- name: AppHost :one
-- The host of this kind that is reached through an app.
SELECT id FROM code_hosts WHERE app AND kind=$1;

-- name: HoldCodeHost :one
SELECT id FROM code_hosts WHERE id=$1 FOR KEY SHARE;

-- name: HostBots :many
-- The bots of the code hosts whose integration is on, for Settings, with the name and kind of their host.
SELECT b.host,b.kind,b.person_id,u.name,b.may_comment,b.mentionable FROM code_host_bots b JOIN people u ON u.id=b.person_id
WHERE b.retired_at IS NULL AND host_on(b.host) ORDER BY EXISTS(SELECT FROM code_hosts h WHERE h.app AND h.id::text=b.host) DESC,u.name;

-- name: EnsureHostBots :exec
-- A host that was connected gets its bot; one reached through an app, while the app is registered.
SELECT host_bot(h.id::text) FROM code_hosts h
WHERE NOT h.app OR EXISTS(SELECT FROM code_host_sites s WHERE s.kind=h.kind);

-- name: SetHostBot :execrows
UPDATE code_host_bots SET may_comment=sqlc.arg(may_comment)::boolean,mentionable=sqlc.arg(mentionable)::boolean
WHERE host=sqlc.arg(host)::text AND retired_at IS NULL AND host_on(host);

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
 r.unreachable_at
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
INSERT INTO code_host_items(host,repository_id,number,kind,title,state,source_updated_at)
VALUES ($1,$2,$3,$4,$5,$6,sqlc.arg(source_updated_at)::timestamptz)
ON CONFLICT(host,repository_id,number) DO UPDATE SET kind=excluded.kind,title=excluded.title,
 state=excluded.state,source_updated_at=excluded.source_updated_at
WHERE code_host_items.source_updated_at<=excluded.source_updated_at;

-- name: DeleteGitHubItem :exec
DELETE FROM code_host_items WHERE host=$1 AND repository_id=$2 AND number=$3;

-- Replaces links found in the text of a host. Manual links and dismissals stay. Only items of the projects that list the
-- repository are found.
-- name: LinkGitHubMentions :many
WITH mentioned AS (
 SELECT w.id FROM projects p JOIN work_items w ON w.project_id=p.id
 WHERE w.number=ANY(sqlc.arg(numbers)::bigint[])
   AND p.key||'-'||w.number::text=ANY(sqlc.arg(refs)::text[])
   AND EXISTS(SELECT 1 FROM project_repositories r WHERE r.project_id=p.id AND r.host=sqlc.arg(host)::text
    AND r.repository_id=sqlc.arg(repository_id)::bigint AND r.unreachable_at IS NULL) AND p.archived_at IS NULL
), linked AS (
 SELECT l.item_id FROM item_code_links l
 WHERE l.host=sqlc.arg(host)::text AND l.repository_id=sqlc.arg(repository_id)::bigint AND l.number=sqlc.arg(number)::bigint
), removed AS (
 DELETE FROM item_code_links l
 WHERE l.host=sqlc.arg(host)::text AND l.repository_id=sqlc.arg(repository_id)::bigint AND l.number=sqlc.arg(number)::bigint
   AND l.source='mention' AND NOT l.dismissed AND l.item_id NOT IN (SELECT id FROM mentioned)
   AND NOT EXISTS(SELECT 1 FROM work_items w JOIN projects p ON p.id=w.project_id WHERE w.id=l.item_id AND p.archived_at IS NOT NULL)
 RETURNING l.item_id,l.host,l.repository_id,l.number
), unlinked AS (
 INSERT INTO item_code_activity(item_id,host,repository_id,number,automatic,linked)
 SELECT item_id,host,repository_id,number,true,false FROM removed
), added AS (
 INSERT INTO item_code_links(item_id,host,repository_id,number,source)
 SELECT id,sqlc.arg(host)::text,sqlc.arg(repository_id)::bigint,sqlc.arg(number)::bigint,'mention' FROM mentioned
 ON CONFLICT DO NOTHING
)
SELECT DISTINCT p.key FROM projects p JOIN work_items w ON w.project_id=p.id
WHERE w.id IN (SELECT id FROM mentioned UNION SELECT item_id FROM linked);

-- name: ListItemGitHubLinks :many
SELECT g.repository_id,g.number,g.kind,g.title,g.state
FROM item_code_links l JOIN code_host_items g USING(host,repository_id,number)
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
INSERT INTO item_code_links(item_id,host,repository_id,number,source,changed_by)
SELECT w.id,sqlc.arg(host)::text,sqlc.arg(repository_id)::bigint,sqlc.arg(number)::bigint,'manual',sqlc.arg(actor)::uuid
FROM work_items w JOIN projects p ON p.id=w.project_id
WHERE p.key=sqlc.arg(key)::text AND w.id=sqlc.arg(item_id)::uuid
 AND project_can(p.id,sqlc.arg(actor)::uuid,'items.write')
ON CONFLICT(item_id,host,repository_id,number) DO UPDATE SET source='manual',dismissed=false,changed_by=excluded.changed_by
RETURNING item_id;

-- name: DismissItemGitHubLink :one
UPDATE item_code_links l SET dismissed=true,changed_by=sqlc.arg(actor)::uuid FROM work_items w JOIN projects p ON p.id=w.project_id
WHERE p.key=sqlc.arg(key)::text AND w.id=sqlc.arg(item_id)::uuid
 AND project_can(p.id,sqlc.arg(actor)::uuid,'items.write')
 AND l.item_id=w.id AND l.host=sqlc.arg(host)::text AND l.repository_id=sqlc.arg(repository_id)::bigint AND l.number=sqlc.arg(number)::bigint
RETURNING l.item_id;

-- name: ListItemGitHubActivity :many
-- What a host did by itself is done by its bot. person is empty for someone who is gone.
SELECT a.id,a.at,a.linked,a.automatic,a.completed,a.repository_id,a.number,g.kind,
 CASE WHEN a.automatic THEN coalesce(bu.name,s.name,'') ELSE coalesce(u.name,'Unknown person') END::text AS name,
 coalesce(CASE WHEN a.automatic THEN b.person_id ELSE u.id END::text,'')::text AS person
FROM item_code_activity a JOIN code_host_items g USING(host,repository_id,number)
JOIN work_items w ON w.id=a.item_id JOIN projects p ON p.id=w.project_id
LEFT JOIN people u ON u.id=a.actor
LEFT JOIN code_host_bots b ON b.host=a.host AND b.retired_at IS NULL LEFT JOIN people bu ON bu.id=b.person_id
LEFT JOIN code_hosts s ON s.id::text=a.host
WHERE a.host=sqlc.arg(host)::text AND p.key=sqlc.arg(key)::text
 AND w.id=sqlc.arg(item_id)::uuid AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read')
ORDER BY a.at DESC,a.id DESC;

-- name: BoardGitHubLinks :many
SELECT l.item_id,g.repository_id,g.number,g.kind,g.title,g.state
FROM item_code_links l JOIN code_host_items g USING(host,repository_id,number)
JOIN work_items w ON w.id=l.item_id JOIN projects p ON p.id=w.project_id
WHERE l.host=sqlc.arg(host)::text AND p.key=sqlc.arg(key)::text
 AND NOT l.dismissed AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read')
ORDER BY g.source_updated_at DESC,g.repository_id,g.number;
-- name: ItemMergeRule :one
-- It does nothing any more when the person who switched it on may not change the item now.
SELECT u.name,(u.active AND project_allows(p.id,u.id,'items.write'))::boolean AS works
FROM item_merge_rules r JOIN people u ON u.id=r.set_by JOIN work_items w ON w.id=r.item_id JOIN projects p ON p.id=w.project_id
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
SELECT state FROM code_host_items WHERE host=$1 AND repository_id=$2 AND number=$3 FOR UPDATE;

-- name: HoldMergeRules :many
-- Two pull requests of one item that are merged at the same moment must not both see the other one open. So the rules
-- are locked first, and ItemsToComplete looks after that.
SELECT r.item_id FROM item_merge_rules r JOIN item_code_links l ON l.item_id=r.item_id
WHERE l.host=$1 AND l.repository_id=$2 AND l.number=$3 AND NOT l.dismissed
ORDER BY r.item_id FOR UPDATE OF r;

-- name: ItemsToComplete :many
SELECT w.id,p.key,r.set_by,done.id AS state_id
FROM item_merge_rules r JOIN people u ON u.id=r.set_by AND u.active
JOIN work_items w ON w.id=r.item_id AND w.archived_at IS NULL JOIN projects p ON p.id=w.project_id
JOIN project_states s ON s.id=w.state_id AND s.state_group NOT IN ('completed','cancelled')
CROSS JOIN LATERAL (SELECT x.id FROM project_states x WHERE x.project_id=p.id AND x.state_group='completed' ORDER BY x.position,x.id LIMIT 1) done
WHERE w.id=ANY(sqlc.arg(item_ids)::uuid[]) AND project_can(p.id,r.set_by,'items.write')
 AND NOT EXISTS(SELECT 1 FROM item_code_links l JOIN code_host_items g USING(host,repository_id,number)
  WHERE l.item_id=w.id AND NOT l.dismissed AND g.kind='pull_request' AND g.state IN ('open','draft'))
ORDER BY p.key,w.number;

-- name: MarkMergeSource :exec
SELECT set_config('app.via','merge',true);

-- name: NoteCompletedByMerge :exec
INSERT INTO item_code_activity(item_id,host,repository_id,number,automatic,linked,completed) VALUES ($1,$2,$3,$4,true,true,true);

-- name: NoteMergeHeld :exec
SELECT note_merge_held(sqlc.arg(item_id)::uuid,sqlc.arg(actor)::uuid,sqlc.arg(bot)::uuid);

-- name: HostBot :one
-- The bot of a host, made the first time. It does what the host does by itself, such as completing an item.
SELECT host_bot(sqlc.arg(host)::text)::uuid AS person_id;

-- name: HostBotMayComment :one
SELECT coalesce((SELECT b.may_comment FROM code_host_bots b WHERE b.person_id=sqlc.arg(bot)::uuid),false)::boolean;

-- name: CommentAsHostBot :exec
INSERT INTO item_activity(item_id,actor,field,new_value,on_behalf_of) VALUES (sqlc.arg(item_id)::uuid,sqlc.arg(bot)::uuid,'comment',sqlc.arg(body)::text,sqlc.arg(actor)::uuid);
