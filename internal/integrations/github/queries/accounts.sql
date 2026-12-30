-- name: PutGitHubAccountState :execrows
INSERT INTO github_account_states(person_id,state_hash,encrypted_verifier,expires_at)
SELECT sqlc.arg(person_id)::uuid,sqlc.arg(state_hash)::bytea,sqlc.arg(encrypted_verifier)::bytea,now()+interval '10 minutes'
FROM github_registered_apps a WHERE a.app_id=sqlc.arg(app_id)::bigint
FOR UPDATE OF a
ON CONFLICT(person_id) DO UPDATE SET state_hash=excluded.state_hash,
 encrypted_verifier=excluded.encrypted_verifier,expires_at=excluded.expires_at;

-- name: ConsumeGitHubAccountState :one
DELETE FROM github_account_states WHERE person_id=$1 AND state_hash=$2 AND expires_at>now()
RETURNING encrypted_verifier;

-- name: SaveGitHubAccount :execrows
INSERT INTO github_accounts(person_id,github_user_id,login,encrypted_token,expires_at)
SELECT sqlc.arg(person_id)::uuid,sqlc.arg(github_user_id)::bigint,sqlc.arg(login)::text,
       sqlc.arg(encrypted_token)::bytea,sqlc.narg(expires_at)::timestamptz
FROM github_registered_apps a WHERE a.app_id=sqlc.arg(app_id)::bigint
FOR UPDATE OF a
ON CONFLICT(person_id) DO UPDATE SET github_user_id=excluded.github_user_id,login=excluded.login,
 encrypted_token=excluded.encrypted_token,expires_at=excluded.expires_at;

-- name: GetGitHubAccount :one
SELECT github_user_id,login,encrypted_token,expires_at FROM github_accounts WHERE person_id=$1;

-- Holds the account while its token is refreshed, because GitHub takes each refresh token once.
-- name: LockGitHubAccount :one
SELECT encrypted_token FROM github_accounts WHERE person_id=$1 FOR UPDATE;

-- name: RefreshGitHubAccount :execrows
UPDATE github_accounts SET encrypted_token=sqlc.arg(encrypted_token)::bytea, expires_at=sqlc.narg(expires_at)::timestamptz
WHERE person_id=$1 AND encrypted_token=sqlc.arg(old_encrypted_token)::bytea;

-- name: DeleteGitHubAccount :exec
WITH removed_state AS (
 DELETE FROM github_account_states st WHERE st.person_id=sqlc.arg(person_id)::uuid
)
DELETE FROM github_accounts a WHERE a.person_id=sqlc.arg(person_id)::uuid;

-- name: DeleteGitHubPerson :exec
WITH accounts AS (DELETE FROM github_accounts WHERE person_id=sqlc.arg(person_id)::uuid),
 states AS (DELETE FROM github_account_states WHERE person_id=sqlc.arg(person_id)::uuid)
DELETE FROM github_app_registration_states WHERE actor=sqlc.arg(person_id)::uuid;
