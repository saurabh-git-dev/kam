---
name: run-tests
description: How to check a change of kam with scripts/check.sh, which picks the tests it can break and skips what already passed on the same code. Use before running go test, scripts/test-db.sh, scripts/e2e.sh, pnpm test or a browser check, and when handing work to another session.
---

# Run tests

One command picks the checks, runs them and says what it did. Run it in Git Bash from the repo root:

```sh
bash scripts/check.sh          # per commit: what the changes since main can break
bash scripts/check.sh --full   # once per finished piece of work: every suite
```

Commit first. A suite that passes on committed code leaves a stamp, and no checkout on this machine runs it again on the
same code. With uncommitted changes in what a suite reads, it runs and leaves no stamp.

## Per commit

`scripts/check.sh` takes the paths that changed since the branch left main:

| What changed | What runs |
|---|---|
| Docs, skills, `.progress/` | Nothing. `scripts/check-commits.sh` if a commit was made |
| Only `ui/` | `web`: types, format, lint, the node tests, and the component tests that can reach the changed files |
| Go, queries, migrations | `build` (gofmt, build, vet), `go` (Go and database tests), and `e2e` of the one area touched, or all of it when a route, a permission, a contract or more than one area changed |
| Go that changes the description of the API | The above, and `web`, whose client is made from it |

While working, run the one test you are on: `bash scripts/test-db.sh ./test/database -run TestName`,
`bash scripts/e2e.sh ./test/core/<area>/...` or `pnpm --dir ui exec vitest run <file>`. Name suites to run only those:
`bash scripts/check.sh go web`.

## Once per finished piece of work

A piece of work is a work item, or a phase of a plan with several commits. When its last commit is in, run
`bash scripts/check.sh --full` once, on the branch that will be merged. It adds the browser tests. After a failure, fix
it and run the same command: the suites that the fix did not touch are skipped.

- **After a merge or a rebase,** run it again if you like: the same code is skipped.
- **One session runs the full check, not both.** Work handed to a side session says in its task who does: the side
  session per commit, the session that merges once at the end.
- **A look at the page by hand** once per piece of work that changed one, after the last commit
  ([add-test](../add-test/SKILL.md)).
- **Never** `test/evals` with a real key.

## When it waits or fails

- At most two heavy runs go at a time on the machine, in all checkouts together. A third says that it waits.
  `KAM_HEAVY_RUNS` changes the number.
- All runs share one Postgres, the container `kam-test-pg`, which stays. Each has databases of its own in it.
- The log of each suite is in the folder the command names, and the failing ones are shown.
- `--no-skip` runs a suite that has a stamp, such as one that fails now and then. `--base REF` compares with something
  other than main.

## In the report

Paste the lines that the command ends with: the commit, what ran, what was skipped and what was not needed.
