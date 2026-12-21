-- name: StoreGitHubRegistrationState :exec
INSERT INTO github_app_registration_states(actor,state_hash,organization,replace_app_id,address,expires_at)
VALUES ($1,$2,$3,$4,$5,now()+interval '10 minutes')
ON CONFLICT(one) DO UPDATE SET actor=excluded.actor,state_hash=excluded.state_hash,
 organization=excluded.organization,replace_app_id=excluded.replace_app_id,address=excluded.address,expires_at=excluded.expires_at;

-- name: ConsumeGitHubRegistrationState :one
DELETE FROM github_app_registration_states
WHERE actor=$1 AND state_hash=$2 AND expires_at>now()
RETURNING organization,replace_app_id,address;

-- name: GetRegisteredGitHubApp :one
SELECT app_id,slug,owner_id,owner_login,owner_type,encrypted_credentials,approved_permissions,active_installation_id,address
FROM github_registered_apps;

-- name: RegisterGitHubApp :one
INSERT INTO github_registered_apps(app_id,slug,owner_id,owner_login,owner_type,encrypted_credentials,address)
SELECT sqlc.arg(app_id)::bigint,sqlc.arg(slug)::text,sqlc.arg(owner_id)::bigint,
 sqlc.arg(owner_login)::text,sqlc.arg(owner_type)::text,sqlc.arg(encrypted_credentials)::bytea,sqlc.arg(address)::text
ON CONFLICT DO NOTHING
RETURNING app_id;

-- name: ReplaceGitHubApp :one
WITH previous AS (
 SELECT active_installation_id FROM github_registered_apps
 WHERE app_id=sqlc.arg(previous_app_id)::bigint
 FOR UPDATE
), replaced AS (
 UPDATE github_registered_apps a
 SET app_id=sqlc.arg(app_id)::bigint,slug=sqlc.arg(slug)::text,owner_id=sqlc.arg(owner_id)::bigint,
     owner_login=sqlc.arg(owner_login)::text,owner_type=sqlc.arg(owner_type)::text,
     encrypted_credentials=sqlc.arg(encrypted_credentials)::bytea,approved_permissions=NULL,active_installation_id=NULL,
     address=sqlc.arg(address)::text
 FROM previous
 RETURNING a.app_id,previous.active_installation_id
), removed_installation AS (
 DELETE FROM github_settings s USING replaced r
 WHERE s.installation_id=r.active_installation_id
), removed_accounts AS (
 DELETE FROM github_accounts account USING replaced r
), removed_account_states AS (
 DELETE FROM github_account_states st USING replaced r
)
SELECT app_id FROM replaced;

-- name: AcceptGitHubInstallation :execrows
WITH delivery AS (
 INSERT INTO github_installation_deliveries(id)
 VALUES (sqlc.arg(delivery_id)::uuid)
 ON CONFLICT DO NOTHING RETURNING id
), approved AS (
 UPDATE github_registered_apps a
 SET approved_permissions=sqlc.arg(permissions)::jsonb,active_installation_id=sqlc.arg(installation_id)::bigint
 FROM delivery WHERE a.app_id=sqlc.arg(app_id)::bigint AND (
   a.active_installation_id=sqlc.arg(installation_id)::bigint
   OR (a.active_installation_id IS NULL AND sqlc.arg(can_activate)::boolean)
 )
 RETURNING a.app_id
)
INSERT INTO github_settings(installation_id,encrypted_secret)
SELECT sqlc.arg(installation_id)::bigint,sqlc.arg(encrypted_secret)::bytea FROM approved
ON CONFLICT(one) DO UPDATE SET installation_id=excluded.installation_id,
 encrypted_secret=excluded.encrypted_secret,revision=github_settings.revision+1,
 last_ping_at=CASE WHEN github_settings.installation_id=excluded.installation_id THEN github_settings.last_ping_at END,
 last_rejected_at=CASE WHEN github_settings.installation_id=excluded.installation_id THEN github_settings.last_rejected_at END,
 last_rejection=CASE WHEN github_settings.installation_id=excluded.installation_id THEN github_settings.last_rejection END;

-- name: RemoveGitHubInstallation :execrows
WITH delivery AS (
 INSERT INTO github_installation_deliveries(id)
 VALUES (sqlc.arg(delivery_id)::uuid)
 ON CONFLICT DO NOTHING RETURNING id
), deactivated AS (
 UPDATE github_registered_apps a SET active_installation_id=NULL,approved_permissions=NULL
 FROM delivery WHERE a.app_id=sqlc.arg(app_id)::bigint
 AND a.active_installation_id=sqlc.arg(installation_id)::bigint
 RETURNING a.app_id
)
DELETE FROM github_settings settings USING deactivated
WHERE settings.installation_id=sqlc.arg(installation_id)::bigint;

-- name: SealedAppSecrets :many
SELECT coalesce(a.encrypted_credentials,'')::bytea AS credentials,coalesce(s.encrypted_secret,'')::bytea AS secret,coalesce(s.installation_id,0)::bigint AS installation_id
FROM github_registered_apps a FULL JOIN github_settings s ON s.one=a.one;

-- name: SealedAccounts :many
SELECT person_id,encrypted_token FROM github_accounts;
