-- name: GetSlackAccountStatus :one
SELECT conn.team_id,conn.team_name,link.slack_user_id,coalesce(link.notify,false)::boolean AS notify,
 COALESCE(challenge.expires_at>now(),false)::boolean AS code_pending,
 (cfg.one IS NOT NULL)::boolean AS sign_in_ready
FROM slack_workspace_connections conn
LEFT JOIN slack_account_links link ON link.team_id=conn.team_id AND link.person_id=sqlc.arg(person_id)::uuid
LEFT JOIN slack_account_challenges challenge ON challenge.team_id=conn.team_id AND challenge.person_id=sqlc.arg(person_id)::uuid
LEFT JOIN slack_sign_in_configs cfg ON cfg.team_id=conn.team_id
WHERE conn.disconnected_at IS NULL;

-- name: StartSlackAccountChallenge :execrows
INSERT INTO slack_account_challenges(person_id,team_id,slack_user_id,code_hash,expires_at)
SELECT sqlc.arg(person_id)::uuid,conn.team_id,sqlc.arg(slack_user_id)::text,sqlc.arg(code_hash)::bytea,now()+interval '10 minutes'
FROM slack_workspace_connections conn WHERE conn.sealed_token=sqlc.arg(sealed_token)::bytea AND conn.disconnected_at IS NULL
ON CONFLICT(person_id) DO UPDATE SET team_id=excluded.team_id,slack_user_id=excluded.slack_user_id,
 code_hash=excluded.code_hash,expires_at=excluded.expires_at,requested_at=now()
WHERE slack_account_challenges.requested_at<=now()-interval '1 minute';

-- name: LinkSlackAccount :one
WITH consumed AS (
 UPDATE slack_account_challenges challenge SET expires_at='-infinity'::timestamptz FROM slack_workspace_connections conn
 WHERE challenge.person_id=sqlc.arg(person_id)::uuid
   AND challenge.code_hash=sqlc.arg(code_hash)::bytea AND challenge.expires_at>now() AND conn.team_id=challenge.team_id
   AND conn.disconnected_at IS NULL
 RETURNING challenge.person_id,challenge.team_id,challenge.slack_user_id
)
INSERT INTO slack_account_links(person_id,team_id,slack_user_id)
SELECT person_id,team_id,slack_user_id FROM consumed
ON CONFLICT(person_id) DO UPDATE SET team_id=excluded.team_id,slack_user_id=excluded.slack_user_id
RETURNING team_id,slack_user_id,notify;

-- name: UnlinkSlackAccount :many
-- It answers the account that was linked, if any.
WITH discarded AS (
 UPDATE slack_account_challenges SET expires_at='-infinity'::timestamptz
 WHERE person_id=sqlc.arg(person_id)::uuid
), discarded_sign_in AS (
 DELETE FROM slack_sign_in_states WHERE person_id=sqlc.arg(person_id)::uuid
)
DELETE FROM slack_account_links WHERE person_id=sqlc.arg(person_id)::uuid RETURNING team_id,slack_user_id;

-- name: ListSlackAccountLinks :many
-- Whose account each one of the connected workspace is.
SELECT link.person_id,link.team_id,link.slack_user_id FROM slack_account_links link
JOIN slack_workspace_connections c ON c.team_id=link.team_id AND c.disconnected_at IS NULL;

-- name: SlackPerson :one
-- The person who linked this Slack account in the connected workspace. Core says whether they are active.
SELECT link.person_id FROM slack_account_links link
JOIN slack_workspace_connections c ON c.team_id=link.team_id AND c.disconnected_at IS NULL
WHERE link.team_id=sqlc.arg(team_id)::text AND link.slack_user_id=sqlc.arg(slack_user_id)::text;

-- name: LockSlackPerson :one
-- SlackPerson, with the link and the connection kept as they are until the transaction ends.
SELECT link.person_id FROM slack_account_links link
JOIN slack_workspace_connections c ON c.team_id=link.team_id AND c.disconnected_at IS NULL
WHERE link.team_id=sqlc.arg(team_id)::text AND link.slack_user_id=sqlc.arg(slack_user_id)::text
FOR SHARE OF link,c;

-- name: DeleteSlackPerson :exec
WITH links AS (DELETE FROM slack_account_links WHERE person_id=sqlc.arg(person_id)::uuid),
 challenges AS (DELETE FROM slack_account_challenges WHERE person_id=sqlc.arg(person_id)::uuid),
 sign_in AS (DELETE FROM slack_sign_in_states WHERE person_id=sqlc.arg(person_id)::uuid)
DELETE FROM slack_install_states WHERE person_id=sqlc.arg(person_id)::uuid;
