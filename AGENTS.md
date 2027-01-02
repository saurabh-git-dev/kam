# Notes for AI agents

kam is a self-hosted platform for a team's knowledge: topics, tasks, decisions and projects in one Postgres
database, with Slack as the place people talk and one query layer that every surface uses. **Pilot** is its AI
(chats, Ask, the Planner, summaries and @Pilot in comments). kam's Slack bot is not Pilot: it is the Slack integration,
which reads messages by rules and asks Pilot as a service only for what its rules cannot read. When available, read the local [.progress/design.md](.progress/design.md) before changing anything. It is the source
for the data model, the permissions model, the stack (D7) and the phase plan.

## Words

- **AI:** models, provider accounts, usage and cost (`core/ai`, `contracts/points/ai`, the `ai_*` tables).
- **Pilot:** kam's assistant, with its sessions, messages, requests, actions, memories, connections and rules
  (`core/pilot`, `contracts/points/pilot`, the `pilot_*` tables, `/api/v1/pilot`).
- **Session:** one conversation with Pilot. Say "chat" only for the web app's chat with Pilot and for a chat service
  outside kam.
- **Bot:** kam's rules bot in a chat service. It is not Pilot.
- **Discussion:** a conversation service outside kam and its conversations (`contracts/points/discussion`,
  `core/discussions`).

## Where code belongs

Read the skill before you start: [add-feature](.claude/skills/add-feature/SKILL.md) for the backend,
[add-migration](.claude/skills/add-migration/SKILL.md) for the database, [add-page](.claude/skills/add-page/SKILL.md) and
[add-component](.claude/skills/add-component/SKILL.md) for the web app. The folders are listed in [docs/layout.md](docs/layout.md) and [ui/README.md](ui/README.md). Tests check them.

One feature is one folder, `internal/core/<area>`: its `routes.go`, `handlers*.go`, `service*.go` and `queries/*.sql`.
An area reads only its own queries; another area's data comes through what that area offers in `service_shared.go`.
`go generate ./...` writes the Go code of every query (`*.gen.go`, never committed) before a build.
`internal/core/router.go` only mounts the areas, and `docs/routes.md` says which file answers each address. Vendors are
in `internal/integrations`, contracts with them in `internal/contracts` (its extension points in `points`, the libraries a provider may use in `kit`), technical blocks in `internal/platform`, and
start-up and the background schedule in `internal/app`. Tests bigger than a unit test go in `test/`.

## Rules

- **No team's specifics in the code.** Names, repos, channels, decision formats and cross-repo rules come from kam
  settings (design §5.1). One server runs one kam: there are no workspaces..
- **Slack is not rebuilt here.** No chat between people, threads or presence in the web app; private
  chats with Pilot are allowed. Conversations stay in Slack; kam stores
  tracked threads and the messages of the channels and threads with sync on, to read only. Only a member of a
  channel reads them, through `core/discussions`.
- **Every read goes through the query layer**, which applies the caller's permissions. The web app, the Slack app, the
  MCP server and Pilot never query the database directly.
- **Visibility travels with the data.** Anything ingested keeps the visibility of its source (private channel members,
  repo access). Never drop it, never widen it.
- **AI only when asked.** Nothing that runs per message or per event calls Claude; only explicit commands, Pilot
  chats, the Summarize buttons and the weekly decision drafts do (design D14). Opening a page never does. A person's
  own saved Pilot reminder counts as asked for: a job may run the model for it, as that person, at the time they set.
  Never one started per event or by someone else's action.
- **The decisions repo owns decision records.** kam drafts them as pull requests in that repo's own format; it does
  not keep its own copy as the source.
- **No secrets in the store.** Ingestion scrubs credentials and skips excluded paths before storing or embedding.
- **Integrations are providers.** Each vendor lives in `internal/integrations/<vendor>`, serves the extension points
  it needs, registers in `internal/integrations/all` and uses only what it is handed: never the database, nor another
  integration ([add-provider](.claude/skills/add-provider/SKILL.md)). Sign-in providers are in
  `internal/signin/<vendor>` and importers of work items from another tracker in `internal/imports/<name>`, each
  separate from integrations even for the same vendor, and they too use only what they are handed. Helpers for one outside service that
  know nothing of kam go in `internal/libs/<name>`.
- **No `switch` or `if` on a provider kind outside its own folder.** Ask the registry of its extension point.
- **UI:** a file holds at most 300 lines; data comes only through the hooks in `shared/api/hooks`, and changes go
  through `useAction`; no swallowed errors ([add-component](.claude/skills/add-component/SKILL.md)).
- **Names say what a thing is or does,** in the words above ([naming](.claude/skills/naming/SKILL.md)).
- **Format before committing:** `gofmt` for Go, `pnpm format` in `ui/` (oxfmt). Run
  [review-clutter](.claude/skills/review-clutter/SKILL.md) over the change.
- **Test what the change touches, when it can fail.** `bash scripts/check.sh` per commit picks what that is;
  `bash scripts/check.sh --full` once per finished piece of work. Both skip what already passed on the same code
  ([run-tests](.claude/skills/run-tests/SKILL.md)).
- **Commit messages are Conventional Commits,** such as `feat(people): email a password link`, because versions and release
  notes are made from them ([commit](.claude/skills/commit/SKILL.md)).
- **Schema changes are migrations.** Add a new one, core's in `internal/core/migrations` and an integration's in its own
  `migrations` with its prefix; never edit an applied one ([add-migration](.claude/skills/add-migration/SKILL.md)).
  The migrations were started again from the schema of 25 Dec 2026, and from then on applied migrations are never edited.
- **A new table, database function or trigger needs a yes first.** Try to do without; if the feature really needs it,
  propose the plan and the schema and wait for the person ([propose-schema](.claude/skills/propose-schema/SKILL.md)).
- **Models:** `claude-opus-5-5` for Ask, the Planner and drafts. Don't change them without running the evals in the
  design's §11.
- Ask before adding a major dependency. Don't fix unrelated code alongside a change.

- Keep temporary development documents, drafts and investigation notes in `.progress/`. Update `.progress/checklist.md` and `.progress/log.md` as work advances. Create them locally as needed.
