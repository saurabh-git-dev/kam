#!/usr/bin/env bash
# Runs the end-to-end suites in test/ against one disposable Postgres. Each suite makes its own database in it, and
# up to E2E_PARALLEL suites (6 by default) run at once. Run in Git Bash from the repo root.
# Arguments go to go test instead of the default package list, such as: ./test/smoke -run TestSmoke
# E2E_SLOW_MS=10 also writes every statement that took longer than that to test/slow.log (run with E2E_PARALLEL=1
# for times that mean something).
bash scripts/generate.sh || exit 1
name=kam-e2e-pg-$$
slow=()
[ -n "$E2E_SLOW_MS" ] && slow=(-c "log_min_duration_statement=$E2E_SLOW_MS" -c "log_line_prefix=")
docker run -d --rm --name "$name" -e POSTGRES_PASSWORD=x -p 127.0.0.1::5432 postgres:16 -c max_connections=400 "${slow[@]}" >/dev/null || exit 1
if [ -n "$E2E_SLOW_MS" ]; then
	trap 'docker logs "$name" 2>&1 | grep -A3 "duration:" > test/slow.log; docker stop "$name" >/dev/null' EXIT
else
	trap 'docker stop "$name" >/dev/null' EXIT
fi
port=$(docker port "$name" 5432/tcp | head -1 | sed 's/.*://')
for _ in $(seq 30); do docker exec "$name" psql -h 127.0.0.1 -U postgres -c 'select 1' >/dev/null 2>&1 && break; sleep 1; done
export GIN_MODE=release
export KAM_TEST_DATABASE_URL="postgres://postgres:x@127.0.0.1:$port/postgres"
packages=("$@")
# test/database has the tests that scripts/test-db.sh runs.
[ ${#packages[@]} -eq 0 ] && packages=($(go list -tags e2e ./test/... | grep -v '/test/database$'))
go test -tags e2e -count=1 -p "${E2E_PARALLEL:-6}" -json "${packages[@]}" | go run -tags e2e ./test/harness/cmd/summary
