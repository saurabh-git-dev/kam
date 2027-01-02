#!/usr/bin/env bash
# Runs the Go tests, including the database ones, against the Postgres of the tests (scripts/test-postgres.sh). Run in
# Git Bash from the repo root. Arguments go to go test, such as: -run TestItemBasics ./test/database
. scripts/test-postgres.sh
. scripts/heavy-run.sh
trap 'end_heavy_run; [ -z "$KAM_TEST_RUN" ] || drop_run_databases' EXIT
# A few tests by name are quick enough to go ahead.
[[ " $* " == *" -run"* ]] || begin_heavy_run || exit 1
bash scripts/generate.sh || exit 1
use_test_postgres || exit 1
export GIN_MODE=release
go test -count=1 "${@:-./...}"
