---
name: add-test
description: How to add an end-to-end, browser or component test to kam, and what the harness checks for you. Use before writing tests in test/, ui/e2e or a *.test.tsx.
---

# Add a test

Pick the smallest kind that proves the change:

| Kind | Where | Runs with |
|---|---|---|
| A rule or query in Go | next to the code, `*_test.go` | `bash scripts/test-db.sh ./test/database -run TestName`, or the folder of the code |
| What an address answers, and to whom | `test/core/<area>/*_test.go` | `task e2e` (or `bash scripts/e2e.sh ./test/core/<area>/...`) |
| A component of `@kam/ui` or a feature | next to it, `*.test.tsx` | `pnpm --dir ui test` |
| A page as people use it | `ui/e2e/<area>/*.spec.ts` | `task e2e:ui` |

These run one kind while you work. Before and after a commit, [run-tests](../run-tests/SKILL.md) says what to run.

## Database tests (`test/database`)

`db := newDatabase(t)` gives the test a migrated database of its own. A test that runs migrations itself takes an empty
one: `openDatabase(t, testdb.Empty(t))`. Every test runs in a process of its own, beside the others, so it may set what a
process shares, such as `slackkit.Client`. One that fails when a query takes too long goes in `runAlone`.

## End-to-end suites (`test/`)

1. Start with `//go:build e2e`. One package per area; each gets its own database, so suites run in parallel.
2. `env := harness.Start(t)` runs kam; `people := env.Seed(t)` gives Owner (root), Admin, Member and Viewer of
   project `harness.Project`, and an Outsider in no project, all signed in. Use `c.Get`, `c.Post`, `.Want(status)`,
   `.JSON(&v)`. `env.Mail.To(t, address)` reads mailed codes and links.
3. Always test who may not: the viewer, the outsider and no session, as well as who may. Something someone may not
   see answers like something that isn't there.
4. Go through the API. `env.DB` is only for what has no address (such as making a retry due now).
5. Never call the outside world: use `httptest` stand-ins, and see `test/core/pilot/main_test.go` for a proxy that
   refuses and records every outside call.

**The harness checks every answer for you** against the API description (what `kam openapi` writes), RFC 9457 problems with RFC 6901 pointers,
kam's list, 201 and 204 rules, the OAuth RFCs on `/api/oauth` and the well-known documents, and JSON-RPC and MCP on
`/mcp`. A finding fails the test. If it is a bug in kam and not in the test, don't fix it in the same change: add it
to `test/harness/known.go` with the reason, report it on the item, and fix it in its own commit.

**Speed:** every request's queries and time are counted. `response.Queries()` gives the count, so a list can be read
with 1 entry and with 20 and must make the same number of queries (`test/speed`). The summary compares every route
with `test/baseline.json`; a route that makes more queries fails the run. If the rise is right, say why and run
with `E2E_BASELINE=write`.

## Webhooks

`test/harness/webhooks` signs calls as GitHub, Gitea, Forgejo, GitLab and Slack do, and its `Receiver` takes kam's
own webhooks and checks them against Standard Webhooks.

## Browser tests (`ui/e2e`)

Use `test` and `as` from `ui/e2e/fixtures.ts`: `const page = await as("member")` opens a page signed in as that person,
and any error in the browser console fails the test. Find things by role and label, as people do, not by class.
Files are indented with 4 spaces.

## Component tests

Vitest with Testing Library in jsdom. jsdom has no Popover API, so an open dialog or popover counts as hidden: query
with `{ hidden: true }` and check its `data-open`.
