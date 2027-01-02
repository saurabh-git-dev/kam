#!/usr/bin/env bash
# Runs the browser tests in ui/e2e against one kam from the Go harness, with the web app built into it. Run in Git
# Bash from the repo root. Arguments go to playwright test, such as: --project board
set -e
name=kam-e2e-ui-pg-$$
docker run -d --rm --name "$name" -e POSTGRES_PASSWORD=x -p 127.0.0.1::5432 postgres:16 >/dev/null
info="$(mktemp -u)-kam-e2e-ui.json"
cleanup() { rm -f "$info"; sleep 1; docker stop "$name" >/dev/null; }
trap cleanup EXIT
port=$(docker port "$name" 5432/tcp | head -1 | sed 's/.*://')
for _ in $(seq 30); do docker exec "$name" psql -h 127.0.0.1 -U postgres -c 'select 1' >/dev/null 2>&1 && break; sleep 1; done
[ -n "$E2E_UI_SKIP_BUILD" ] || pnpm --dir ui build
export GIN_MODE=release KAM_TEST_DATABASE_URL="postgres://postgres:x@127.0.0.1:$port/postgres" E2E_UI_INFO="$info"
go test -tags e2e -count=1 -timeout 0 -run TestServe ./test/harness/serve > "$info.log" 2>&1 &
for _ in $(seq 120); do [ -f "$info" ] && break; sleep 1; done
[ -f "$info" ] || { cat "$info.log"; echo "kam did not start"; exit 1; }
cd ui && pnpm exec playwright test "$@"
