---
name: run-tests
description: Which tests of kam to run for a change, and when, so that a slow run happens once and not after every commit. Use before running go test, scripts/test-db.sh, scripts/e2e.sh, pnpm test or a browser check, and when handing work to another session.
---

# Run tests

Run the smallest check that can fail for the change, when it can fail. A run that cannot fail for this change is
skipped, and a run that already passed on this code is not repeated.

`bash scripts/test-db.sh` with no arguments starts a Postgres, makes some 45 databases and runs every Go package
uncached. It is the slowest step by far. `bash scripts/e2e.sh` without arguments is next. Both take arguments: pass
the packages you mean.

## Per commit: only what the change touches

| The commit changes | Run | Don't run |
|---|---|---|
| Go in one area or one integration | `go build ./...`, `go vet` and `go test` on its folder; its own database or end-to-end suite, such as `bash scripts/test-db.sh ./test/database -run TestName` or `bash scripts/e2e.sh ./test/core/<area>/...` | The full `test-db.sh`, other areas' suites |
| A migration, a query, a trigger | The above, and `bash scripts/test-db.sh -run 'TestMigrations\|TestFold' ./test/database` | The full run, until the phase is done |
| A contract in `internal/contracts`, a host service, `internal/layout_test.go` rules | `go build ./...`, `go test ./internal/... ./test/contracts/...` and the suites of the areas that use it | |
| Only `ui/` | `pnpm --dir ui exec tsc --noEmit` and `pnpm --dir ui test` (it checks the format and lints, but does not type-check). While working, `pnpm --dir ui exec vitest run <file>` | Any Go test, `test-db.sh`, `e2e.sh` |
| Only docs, comments, a skill, `.progress/` | Nothing. `scripts/check-commits.sh` if a commit was made | Everything else |

`gofmt -l` and `go build ./...` are quick: run them every time Go changed.

## Once per finished piece of work: the full runs

A piece of work is a work item, or a phase of a plan with several commits. When its last commit is in, run on the
branch that will be merged, once:

1. `bash scripts/test-db.sh` in full, if any Go, query or migration changed.
2. `bash scripts/e2e.sh` in full, if a route, a permission, a contract or more than one area changed. Otherwise
   only the suites of the areas touched. In a fresh worktree run `pnpm --dir ui build` first: two suites read the built
   web app and answer 404 without it.
3. `pnpm --dir ui test`, if `ui/` changed and it has not run on the last UI commit.

The three scripts may run side by side to save time, but each starts with `scripts/generate.sh`, which writes the
same `*.gen.go` files: two that start together fail to compile. Start one, wait until it is past "generate" (its
Postgres container is up), then start the others.

A failure is fixed and **only the failing packages** run again; the full run is repeated only if the fix reached
beyond them.

## Not again

- **After a fast-forward merge or a clean rebase onto code that already passed,** the full run is not repeated: the
  code is the same. Run it again only when the merge brought in other people's commits or had conflicts, and then
  only once.
- **One session runs the full suite, not both.** Work handed to a side session says in its task who does: the side
  session per commit as above, the session that merges once at the end.
- **The browser** (`task e2e:ui`, or a look by hand) once per piece of work that changed a page, after the last
  commit, not per commit ([add-test](../add-test/SKILL.md)).
- **Never** `test/evals` with a real key.

## In the report

Say which runs were made on which commit, and which were left out and why, so nobody repeats them to be sure.
