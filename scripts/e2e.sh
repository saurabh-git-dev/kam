#!/usr/bin/env bash
# Runs the end-to-end suites in test/ against the Postgres of the tests (scripts/test-postgres.sh). Each suite makes its
# own database in it, and up to E2E_PARALLEL suites (6 by default) run at once. Run in Git Bash from the repo root.
# Arguments go to go test instead of the default package list, such as: ./test/smoke -run TestSmoke
# E2E_SLOW_MS=10 also writes every statement that took longer than that to test/slow.log (run with E2E_PARALLEL=1
# for times that mean something). That run has a Postgres of its own.
. scripts/test-postgres.sh
. scripts/heavy-run.sh
trap 'end_heavy_run; [ -z "$KAM_TEST_RUN" ] || drop_run_databases' EXIT
[[ " $* " == *" -run"* ]] || begin_heavy_run || exit 1
bash scripts/generate.sh || exit 1
if [ -n "$E2E_SLOW_MS" ]; then
	slow="kam-e2e-slow-$$"
	trap 'end_heavy_run; docker logs "$slow" 2>&1 | grep -A3 "duration:" > test/slow.log; docker rm -fv "$slow" >/dev/null' EXIT
	use_test_postgres "$slow" -c "log_min_duration_statement=$E2E_SLOW_MS" -c "log_line_prefix=" || exit 1
else
	use_test_postgres || exit 1
fi
export GIN_MODE=release
packages=("$@")
# test/database has the tests that scripts/test-db.sh runs.
[ ${#packages[@]} -eq 0 ] && packages=($(go list -tags e2e ./test/... | grep -v '/test/database$'))
go test -tags e2e -count=1 -p "${E2E_PARALLEL:-6}" -json "${packages[@]}" | go run -tags e2e ./test/harness/cmd/summary
