-- name: LinkedSlackAccounts :many
-- The people who linked these Slack accounts. Core says which of them are active, and their names.
SELECT slack_user_id,person_id FROM slack_account_links
WHERE team_id=sqlc.arg(team_id)::text AND slack_user_id=ANY(sqlc.arg(slack_user_ids)::text[]);

-- name: SlackMembersOf :many
SELECT slack_user_id,person_id FROM slack_account_links
WHERE team_id=sqlc.arg(team_id)::text AND person_id=ANY(sqlc.arg(people)::uuid[]);
