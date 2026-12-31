---
name: add-feature
description: Where backend code of kam belongs and how to add an address, a rule or a background job. Use before adding or moving Go code in internal/.
---

# Add a feature to the backend

Everything about one area of kam is in one folder, `internal/core/<area>` (board, items, projects, wiki, pilot …):

| File | What it holds |
|---|---|
| `routes.go` | its addresses, with what each reads and answers: `func (s Handlers) Routes(g *spec.Group)` |
| `handlers.go`, `handlers_<topic>.go` | HTTP only: read the input, call the service, write the answer; the API's types |
| `service.go`, `service_<topic>.go` | the rules and transactions, also what Slack, MCP, Pilot and jobs call |
| `queries/*.sql` | its queries; `go generate ./...` writes their Go beside them, as package `queries` in `*.gen.go` files that git ignores |
| `service_shared.go` | what other parts of kam may call of its queries, each on the database or the caller's transaction |

`internal/core/router.go` only mounts each area's routes on a group with its middleware. `docs/routes.md` lists every
address with the file that answers it.

1. **Query:** write it in `internal/core/<area>/queries/<area>.sql`, with the caller's permissions in the query itself
   (`project_can`, `can`), then run `go generate ./...`. It writes the Go code with the sqlc pinned in `go.mod`; a
   fresh checkout builds only after it. Never edit or commit a `*.gen.go` file. A query belongs to the area that uses
   it, and the area reads it on its own `s.Queries` (in a transaction, `s.Queries.WithTx(tx)`). Another area never
   imports those queries (`TestOwnQueries`): when it needs them, the owning area offers a function in its
   `service_shared.go` that takes the database or the caller's transaction, such as `items.AddItem(ctx, tx, …)`, or
   a rule such as `items.MoveItems`. What the whole instance shares (permissions with `Can`, its settings, the
   history, the signed-in session, background work) is in `internal/core/app/queries`, read through `s.Shared()`.
2. **Rule:** a rule goes in the area's `service*.go`. A service knows nothing about HTTP and never imports gin,
   `core/base` or `core/spec`. `internal/core/services` builds every service once; a new one goes there. Another area
   uses it through its service, never its handlers. Something from outside kam, such as a code host, an AI model or
   Slack, is a provider ([add-provider](../add-provider/SKILL.md)); what it needs of core, the point's core answers
   (`pilot.Core` from `core/pilot`, `codehost.Core` from `core/codehosts`), and the host services of any provider's
   `Plug.Host` from `core/host`. A rule that needs nothing but a message's text, such as the rules that read a message
   to the chat bot, is a library the provider calls (`internal/contracts/kit/commands`), not a service of core.
3. **Handler:** a method of the area's `Handlers` in `handlers*.go` reads the request, calls the service, and answers.
   What all handlers share is in `internal/core/base`. Read the signed-in person with `base.Me(c)`, never with a string
   key. Something sensitive, such as a new way into an account, starts with `if !s.RecentProof(c) { return }`. There
   is no workspace: one server runs one kam.
4. **Address:** one line in the area's `routes.go` (the [add-route skill](../add-route/SKILL.md)), with the right it
   needs, that also says what it reads and answers: `.Reads(T{})`, `.Query(T{})`, `.Returns(200, A{})` (`nil` for
   204), `.Raw(200, "text/html")` or `.Redirects(302)`, and `.Problems(404, ...)`. Answers and request bodies are named
   Go types in the area's package, never `gin.H`; a list is `base.Page[T]`. Struct tags say what Go can't:
   `enum:"a,b"`, `format:"date"`, `nullable:"true"`, `doc:"..."`. Stored JSON passed on as it is is `base.Raw[T]`,
   described as T. A NOT NULL timestamptz that sqlc reads as `pgtype.Timestamptz` is named in
   `internal/core/present.go`. The database keeps kinds and statuses as text, never as enums: to answer only some
   values, map the row to the area's own type with an `enum` tag. Then run
   `KAM_UPDATE_ROUTES=1 go test ./internal/core -run TestRoutesDocument`, which writes `docs/routes.md`, and
   `pnpm generate` in `ui/` (needs Go and Java), which writes the API description (`kam openapi`) and the web app's
   client from it. Git keeps neither.
   The web app calls kam through `ui/src/shared/api/hooks/<area>.ts`. The end-to-end tests check every real answer
   against its declaration.
5. **Job:** an entry in `app.Schedule` in `internal/app/jobs_schedule.go` (the [add-job skill](../add-job/SKILL.md)).
   A job never calls a model by itself (see AGENTS.md).
6. **Setting:** only `internal/platform/config` reads the environment. Describe a new one in the README.
7. **Email:** every email is an `email.Letter`, drawn by the one layout in `internal/platform/email/letter.html`. Write
   it as a function in the area's `letters.go` that takes what it says and returns the letter with its subject, add
   it with made-up content to the area's `EmailSamples`, and send it with `s.SendLetter`. The footer's `Why` says why
   the person got it. `go run ./cmd/kam email-previews` writes one page with all of them to `.kam/email-previews.html`; look at it after a change
   to a letter or to the layout.

Code that is not an area goes elsewhere: start-up and the schedule in `internal/app`, what every part shares in
`internal/core/app`, technical blocks with no rules of kam in `internal/platform`, the contracts between core and
integrations in `internal/contracts` (one folder per extension point in `points`, the libraries a provider may use in
`kit`, core's services for providers in `host`), vendors in `internal/integrations/<vendor>`.

[docs/architecture.md](../../../docs/architecture.md) follows a request through these layers.

Answers to people say what happened and what they can do, in plain words.

## Tests

**How much:** match the test to the change. A small change gets a minor test of its logic: run the tests of the package
you touched (`go test ./internal/core/<area>/...`). Run everything, and a test stack, only when the change is significantly
bigger or changes several things at once: a migration, a permission, more than one area, or how surfaces talk to each other.

- `bash scripts/test-db.sh` runs everything with an empty Postgres in Docker. Without it, database tests are skipped.
  [run-tests](../run-tests/SKILL.md) says which run a change needs and when.
- Put a unit test beside its code, a test that needs the database and covers several areas in `test/database`,
  and an end-to-end test of an area in `test/core/<area>` ([add-test](../add-test/SKILL.md)).
- Always test who may **not** see or change it: another project, a viewer, someone outside.
- `internal/layout_test.go` fails when code is in the wrong folder, and says where it belongs.
