#!/usr/bin/env bash
# Runs the Go tests, including the database ones, against a disposable Postgres. Run in Git Bash from the repo root.
# Arguments go to go test, such as: -run TestItemBasics ./test/database
# Docker picks a free port, because Windows reserves ranges of them that change with every start.
bash scripts/generate.sh || exit 1
name=kam-test-pg-$$
docker run -d --rm --name "$name" -e POSTGRES_PASSWORD=x -p 127.0.0.1::5432 postgres:16 -c max_connections=400 -c fsync=off -c synchronous_commit=off -c full_page_writes=off >/dev/null || exit 1
trap 'docker stop "$name" >/dev/null' EXIT
port=$(docker port "$name" 5432/tcp | head -1 | sed 's/.*://')
for _ in $(seq 30); do docker exec "$name" psql -h 127.0.0.1 -U postgres -c 'select 1' >/dev/null 2>&1 && break; sleep 1; done
export GIN_MODE=release
# The fold test compares schemas by pg_dump, which it runs in this container.
export KAM_TEST_PG_CONTAINER="$name"
export KAM_TEST_DATABASE_URL="postgres://postgres:x@127.0.0.1:$port/postgres"
go test -count=1 "${@:-./...}"
