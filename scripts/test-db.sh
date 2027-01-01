#!/usr/bin/env bash
# Runs the Go tests, including the database ones, against a disposable Postgres. Run in Git Bash from the repo root.
# Arguments go to go test, such as: -run TestItemBasics ./test/database
# Docker picks a free port, because Windows reserves ranges of them that change with every start.
bash scripts/generate.sh || exit 1
name=kam-test-pg-$$
docker run -d --rm --name "$name" -e POSTGRES_PASSWORD=x -p 127.0.0.1::5432 postgres:16 >/dev/null || exit 1
trap 'docker stop "$name" >/dev/null' EXIT
port=$(docker port "$name" 5432/tcp | head -1 | sed 's/.*://')
for _ in $(seq 30); do docker exec "$name" psql -h 127.0.0.1 -U postgres -c 'select 1' >/dev/null 2>&1 && break; sleep 1; done
export GIN_MODE=release
# The fold test compares schemas by pg_dump, which it runs in this container.
export KAM_TEST_PG_CONTAINER="$name"
for x in INSTANCE SLACK_APP SLACK GITHUB SLACK_NOTIFICATIONS SLACK_THREADS SLACK_PILOT SLACK_KEEP SLACK_ACCOUNTS GITHUB_CODE_HOST ITEM_UNDO HOST_WORK DISCUSSION DISCUSSION_POSTS DISCUSSION_MOVE SUBSCRIPTIONS SLACK_SUBSCRIPTIONS DISCUSSION_READERS DISCUSSION_MESSAGES DISCUSSION_CHANNELS DISCUSSION_JOBS DISCUSSION_FILES DISCUSSION_RESTORE SLACK_DISCUSSIONS ITEMS MOVE BOARD SCALE PILOT_SUMMARIES PILOT_SESSIONS PILOT_REMINDERS INBOX INBOX_KINDS RULES DIGESTS MIGRATIONS DETACH INTEGRATION_BACK STEPUP BACKUPS REACTIONS FOLD SCENARIOS SECRET_KEY COMMENTS PROJECT_COPY; do
 docker exec "$name" psql -U postgres -qc "create database ${x,,}" || exit 1
 export "KAM_TEST_${x}_DATABASE_URL=postgres://postgres:x@127.0.0.1:$port/${x,,}"
done
go test -count=1 "${@:-./...}"
