-- name: SaveSlackSignInConfig :execrows
INSERT INTO slack_sign_in_configs(team_id,client_id,encrypted_client_secret)
SELECT c.team_id,sqlc.arg(client_id)::text,sqlc.arg(encrypted_client_secret)::bytea
FROM slack_workspace_connections c WHERE c.disconnected_at IS NULL
ON CONFLICT(one) DO UPDATE SET config_id=gen_random_uuid(),team_id=excluded.team_id,
 client_id=excluded.client_id,encrypted_client_secret=excluded.encrypted_client_secret;

-- name: GetSlackSignInConfig :one
SELECT cfg.config_id,cfg.team_id,cfg.client_id,cfg.encrypted_client_secret
FROM slack_sign_in_configs cfg JOIN slack_workspace_connections c USING(one)
WHERE cfg.team_id=c.team_id AND c.disconnected_at IS NULL;

-- name: StartSlackSignIn :execrows
INSERT INTO slack_sign_in_states(person_id,config_id,team_id,state_hash,nonce,expires_at,expected_slack_user_id)
SELECT sqlc.arg(person_id)::uuid,cfg.config_id,cfg.team_id,sqlc.arg(state_hash)::bytea,sqlc.arg(nonce)::text,now()+interval '10 minutes',sqlc.arg(expected_slack_user_id)::text
FROM slack_sign_in_configs cfg JOIN slack_workspace_connections c USING(one)
WHERE cfg.config_id=sqlc.arg(config_id)::uuid AND cfg.team_id=c.team_id AND c.disconnected_at IS NULL
ON CONFLICT(person_id) DO UPDATE SET config_id=excluded.config_id,team_id=excluded.team_id,state_hash=excluded.state_hash,
 nonce=excluded.nonce,expires_at=excluded.expires_at,expected_slack_user_id=excluded.expected_slack_user_id;

-- name: GetSlackSignInState :one
SELECT s.nonce,s.config_id,s.expected_slack_user_id FROM slack_sign_in_states s
WHERE s.person_id=$1 AND s.state_hash=$2 AND s.expires_at>now();

-- name: FinishSlackSignIn :one
WITH consumed AS (
 DELETE FROM slack_sign_in_states s USING slack_sign_in_configs cfg,slack_workspace_connections c
 WHERE s.person_id=sqlc.arg(person_id)::uuid
   AND s.state_hash=sqlc.arg(state_hash)::bytea AND s.expires_at>now()
   AND s.config_id=sqlc.arg(config_id)::uuid AND cfg.config_id=s.config_id AND c.team_id=cfg.team_id AND c.disconnected_at IS NULL
   AND (s.expected_slack_user_id='' OR s.expected_slack_user_id=sqlc.arg(slack_user_id)::text)
 RETURNING s.person_id,s.team_id
)
INSERT INTO slack_account_links(person_id,team_id,slack_user_id)
SELECT person_id,team_id,sqlc.arg(slack_user_id)::text FROM consumed
ON CONFLICT(person_id) DO UPDATE SET team_id=excluded.team_id,slack_user_id=excluded.slack_user_id
RETURNING slack_user_id,notify;
