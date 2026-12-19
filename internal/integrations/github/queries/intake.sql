-- name: LockInstallation :one
-- Holds the App while the repositories of projects follow its active installation, so a later change wins.
SELECT app_id FROM github_registered_apps WHERE active_installation_id=$1 FOR UPDATE;

-- name: RecordGitHubDelivery :execrows
WITH current_installation AS (
 SELECT settings.installation_id FROM github_settings settings
 WHERE settings.installation_id=sqlc.arg(installation_id)::bigint
   AND settings.revision=sqlc.arg(settings_revision)::bigint
), observed AS (
 INSERT INTO github_observed_repositories(installation_id,repository_id)
 SELECT installation_id,sqlc.narg(repository_id)::bigint FROM current_installation
 WHERE sqlc.narg(repository_id)::bigint IS NOT NULL
 ON CONFLICT DO NOTHING
)
INSERT INTO github_deliveries(id,installation_id,repository_id,event,action,subject_id,subject_number)
SELECT sqlc.arg(delivery_id)::uuid,s.installation_id,sqlc.narg(repository_id)::bigint,
 sqlc.arg(event)::text,sqlc.arg(action)::text,sqlc.narg(subject_id)::bigint,sqlc.narg(subject_number)::bigint
FROM current_installation s
ON CONFLICT(id) DO NOTHING;

-- name: LastGitHubDelivery :one
SELECT received_at,event FROM github_deliveries WHERE installation_id=$1 ORDER BY received_at DESC,id DESC LIMIT 1;
-- name: GetGitHubWorkspaceSettings :one
SELECT installation_id,encrypted_secret,revision FROM github_settings;

-- name: GetGitHubInstallation :one
SELECT installation_id FROM github_settings;

-- name: SaveGitHubWorkspaceSettings :exec
INSERT INTO github_settings(installation_id,encrypted_secret)
VALUES ($1,$2)
ON CONFLICT(one) DO UPDATE SET installation_id=excluded.installation_id,
 encrypted_secret=excluded.encrypted_secret,revision=github_settings.revision+1,
 last_ping_at=NULL,last_rejected_at=NULL,last_rejection=NULL;

-- name: ObserveGitHubRepositories :exec
INSERT INTO github_observed_repositories(installation_id,repository_id)
SELECT settings.installation_id,ids.id
FROM github_settings settings CROSS JOIN unnest(sqlc.arg(repository_ids)::bigint[]) AS ids(id)
WHERE settings.installation_id=$1 AND ids.id>0
ON CONFLICT DO NOTHING;

-- name: ListObservedGitHubRepositories :many
SELECT repository_id FROM github_observed_repositories WHERE installation_id=$1 ORDER BY repository_id;

-- name: GetGitHubWebhookStatus :one
SELECT last_ping_at,last_rejected_at,last_rejection
FROM github_settings WHERE installation_id=$1;

-- name: RecordGitHubPing :exec
UPDATE github_settings SET last_ping_at=now()
WHERE revision=$1;

-- name: RecordGitHubRejection :exec
UPDATE github_settings SET last_rejected_at=now(),last_rejection=sqlc.arg(reason)::text
WHERE revision=$1
 AND (last_rejected_at IS NULL OR last_rejected_at < now()-interval '10 seconds');
