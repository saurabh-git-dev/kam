# Layout

Where the code of kam lives, and how to find the file behind an address. [architecture.md](architecture.md) follows a request through these folders.


## Find your way

One feature is one folder, `internal/core/<area>`. To follow `POST /api/v1/projects/:key/labels`:
[docs/routes.md](routes.md) says its handler is in `internal/core/board/handlers_customize.go`;
`internal/core/router.go` mounts the board's `routes.go` on the project group with its middleware; the handler calls
the board's service in `service*.go`, whose SQL is in `queries/board.sql`; `go generate ./...` writes its Go beside it. A provider's
addresses are in its own folder under `internal/integrations`.

| Path | What |
|---|---|
| `cmd/kam` | The binary: `serve`, `migration …`, `account …`, `restore`, and `routes` and `jobs`, which list every address and the background work |
| `internal/app` | Start-up (`app.Start`) and the one schedule of background work in `jobs_schedule.go` |
| `internal/core/<area>` | One folder per area: `board`, `items`, `projects`, `wiki`, `inbox`, `notifications`, `ai`, `pilot`, `accounts`, `people`, `settings`, `backups`, `webhooks`, `codehosts`, `host`, `discussions`, `mcp` …, each with its `routes.go`, `handlers*.go`, `service*.go` and `<area>.sql` |
| `internal/core/notifications/channels/<name>` | Core's own notification channels, `inbox`, `email` and `web`, each on the `notification` point like a provider's, with what it declares and how it sends; `internal/core/notifications` keeps the pipeline they share: rules, scheduling and delivery |
| `internal/core/router.go` | Mounts every area's routes on its group with its middleware. `base`, `middleware` and `spec` are what all handlers share |
| `internal/core/spec` | Turns the route declarations into the OpenAPI description (`kam openapi`), from which `pnpm generate` in `ui/` writes `docs/openapi.json` and the web app's client in `ui/packages/api`, neither in git, and checks real answers against them. `docs/routes.md` lists every route with its file |
| `internal/core/access`, `internal/core/<area>/queries` | Who may see what, and each area's queries (the query layer every read goes through); `internal/core/app/queries` holds what the whole instance shares |
| `internal/contracts` | What core and the providers agree on, in four kinds: see [Contracts](#contracts) below |
| `internal/integrations/<vendor>` | Integrations, one folder per vendor, each a provider on the extension points it serves: code hosts, AI models for Pilot, Slack on the discussion point (kam's Slack bot, which is not Pilot). Each keeps its own tables in its `migrations` folder, named with its prefix such as `slack_`. Listed once in `internal/integrations/all` |
| `internal/signin/<vendor>` | Sign-in providers, apart from the integrations even for the same vendor |
| `internal/imports/<name>` | Importers that read work items from another tracker or a file (`linear`, `jira`, `github`, `trello`, `csv`, which also reads Asana and Jira exports) on the `importer` point, apart from the integrations even for the same vendor and not on the Integrations page. `internal/core/imports` runs the import: a preview the admin checks, then the items |
| `internal/libs/<name>` | Helpers for one outside service that know nothing of kam: `slack` (Block Kit, mrkdwn, the Web API, signatures), `gitea` (the Gitea and Forgejo API), `openaicompat` |
| `internal/platform/<name>` | Technical blocks with no rules of kam: `config` (the only place that reads the environment), `email`, `objectstore`, `web` (the embedded UI) … |
| `internal/core/migrations` | Core's migrations (`NNNN_<area>_<what>.sql`, tables, functions and triggers) |
| `internal/database` | The runner in `migration`; `go generate ./internal/database/migrations` combines core's migrations and each integration's into the gitignored `migrations` folder, with `sqlc.yaml`, and runs sqlc. It does nothing when nothing changed, and replaces files one by one, so a build can run beside it. `docs/schema` describes the tables |
| `internal/core/app`, `internal/platform/support` | What everything shares, and small helpers |
| `test/database`, `test/fakes`, `test/contracts` | Tests that need a database and cover several areas, the fakes of outside services, and the contract test every provider runs |
| `test/testdb` | Gives a test a database of its own: empty, or a copy of a template that the migrations ran on once |
| `ui/` | The React web app, embedded into the binary at build. [ui/README.md](../ui/README.md) has its folders |
| `scripts/check.sh` | Runs the checks that a change can break and skips what already passed on the same code; people, agents and GitHub use it ([run-tests](../.claude/skills/run-tests/SKILL.md)) |
| `scripts/test-db.sh` | Runs all Go tests with a Postgres in Docker |
| `scripts/test-postgres.sh`, `scripts/heavy-run.sh` | What the test scripts share: one Postgres container for all checkouts, `kam-test-pg`, which stays running, and a limit of `KAM_HEAVY_RUNS` (2) heavy runs at a time on the machine |
| `scripts/check-commits.sh` | Checks that commit messages follow [the commit skill](../.claude/skills/commit/SKILL.md) |
| `.githooks` | Git hooks, turned on in a clone with `git config core.hooksPath .githooks`: `commit-msg` runs that check on the message being written |
| `scripts/release-notes.sh`, `scripts/release-tags.sh`, `scripts/install-semantic-release.sh`, `scripts/put-section.sh` | What the release workflows run: the notes from the commits, the image tags of a version, the checked download of go-semantic-release, and one part of a release's text |
| `.github/workflows` | Tests on GitHub, and how a release is built. [releases.md](releases.md) explains them |
| `test/harness` | The end-to-end harness: kam on a free port with its own database and mail catcher, seeded people, and checkers that hold every answer to the API description, RFC 9457, the OAuth RFCs, MCP and Standard Webhooks |
| `test/core/<area>`, `test/integrations` | The end-to-end suites, one per area and one for the integrations, each with who may and who may not. `task e2e` runs them (`scripts/e2e.sh`), and `task e2e:ui` runs the browser tests in `ui/e2e`. [The add-test skill](../.claude/skills/add-test/SKILL.md) says how to add one |
| `test/evals` | Requests to Pilot asked of the real model, checked by its tool calls. They cost money and run only with `KAM_EVAL_ANTHROPIC_KEY`; run them before changing Pilot's prompt, its tools or its model |
| `test/baseline.json` | Queries and times per route from the last accepted run. A run that makes more queries fails; `E2E_BASELINE=write` saves a new one |
| `deploy/` | Docker Compose and the optional AWS CDK stack |
| `docs/` | How the backend fits together ([architecture.md](architecture.md)), deployment notes, each MCP tool's request and answer in [mcp/](mcp/README.md), and the README's teaser video in `media/` |

## Contracts

`internal/contracts` holds what core and the providers agree on, grouped by kind. `internal/layout_test.go` keeps each
point in its own folder and nothing else declaring one.

| Kind | What it is for |
|---|---|
| `points/<point>` | One extension point per folder, the one `extension.Point` a provider can implement and its types: `ai`, `auth`, `bot`, `codehost`, `discussion`, `importer`, `notification` and `pilot`, Pilot's surfaces and Pilot as a service that core hands a chat service's bot |
| `kit/<name>` | Libraries a provider may import: `commands`, the rules that read a message to the bot, and `icon` |
| `host` | The services core offers every provider in its Plug |
| `provider`, `extension` | The mechanism: how a provider registers, is plugged and mounted, and what a point is |


