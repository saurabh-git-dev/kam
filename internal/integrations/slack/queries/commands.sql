-- name: ConfigureSlackCommands :execrows
UPDATE slack_workspace_connections SET encrypted_signing_secret=sqlc.arg(encrypted_signing_secret)::bytea
WHERE disconnected_at IS NULL;
