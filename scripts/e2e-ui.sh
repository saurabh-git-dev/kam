#!/usr/bin/env bash
# Runs the browser tests in ui/e2e against one kam from the Go harness, with the web app built into it. Run in Git
# Bash from the repo root. Arguments go to playwright test, such as: --project board
# E2E_UI_SKIP_BUILD=1 uses the web app that is already built.
set -e
. scripts/test-postgres.sh
. scripts/heavy-run.sh
info="$(mktemp -u)-kam-e2e-ui.json"
cleanup() {
	# kam stops when the file is gone.
	rm -f "$info"
	[ -z "$server" ] || wait "$server" || true
	end_heavy_run
	[ -z "$KAM_TEST_RUN" ] || drop_run_databases
}
trap cleanup EXIT
begin_heavy_run
bash scripts/generate.sh
use_test_postgres
[ -n "$E2E_UI_SKIP_BUILD" ] || pnpm --dir ui build
export GIN_MODE=release E2E_UI_INFO="$info"
go test -tags e2e -count=1 -timeout 0 -run TestServe ./test/harness/serve > "$info.log" 2>&1 &
server=$!
for _ in $(seq 120); do [ -f "$info" ] && break; kill -0 "$server" 2>/dev/null || break; sleep 1; done
[ -f "$info" ] || { cat "$info.log"; echo "kam did not start"; exit 1; }
# Not by cd: cleanup needs this folder.
(cd ui && pnpm exec playwright test "$@")
