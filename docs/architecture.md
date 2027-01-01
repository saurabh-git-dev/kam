# How the backend fits together

[layout.md](layout.md) lists the folders. This page follows a request through them and says where routes,
middleware, the request's context and background work live. The add-feature, add-route and add-job skills in
`.claude/skills` say how to add each.

## A request, from address to answer

`GET /api/v1/projects/:key/items/:item`:

1. `internal/core/router.go` sets up the layers. First the middleware that every request passes: `registry.Mark` puts
   the route's flags on the request, `base.RequestIDs` gives it an id, then recovery, the answer checker and
   `Protect`, which refuses changes sent by another site. Then the public, webhook and MCP routes; `/api` behind
   `RequireSession`; and `/api/v1` behind `RequireRole` as well, which hides it from a person without an kam role.
2. `internal/core/items/routes.go` declares the route: which handler answers, and what it reads and answers.
   [routes.md](routes.md) lists every route with its file.
3. `RequireSession` finds who is signed in and stores them with `base.SetPerson`.
4. `internal/core/items/handlers_details.go` `ItemDetails` reads them with `base.Me(c)` and calls `s.Queries.ItemDetails`.
5. The SQL in `internal/core/items/queries/items.sql`, generated beside it, checks `project_can(p.id, actor, 'project.read')`.
6. No row becomes a 404 through `base.ItemError`.

Permissions are checked in the query, never in Go. Keep it that way: every read goes through the query layer.

One server runs one kam. Nothing is scoped by a workspace: settings that exist once (AI, delivery, Slack, GitHub)
are one row each, keyed like `instance_settings`, and the name of the kam is `instance_settings.name`.

## Routes

- **One file per area** in `internal/core`: `public`, `person`, `apps`, `settings`, `people`, `inbox`, `wiki`,
  `search` and `items`, `pilot`, `board`, `projects`, plus `slack`, `github` and `mcp`. Each route says what it reads
  and answers, and `internal/core/spec` turns that into the OpenAPI description, which kam serves at `/api/v1/openapi.json` and
  `kam openapi` writes.
- **Flags** say how the middleware treats a route, where the route is declared: `.Is(base.OpenWhenArchived)`,
  `base.Personal`, `base.BeforeLinking`, `base.AnyOrigin`, `base.Signed`. The middleware asks `base.Flagged(c, …)`;
  it keeps no lists of paths.
- `kam routes` prints every address with its area and handler.

## What a request carries

Only the helpers in `internal/core/base` read or write the request's context:

| Helper | What |
|---|---|
| `base.Me(c)` | the person who is signed in, behind `RequireSession` |
| `base.RequestID(c)` | the request's id, for log lines and problem answers |
| `base.Flagged(c, flag)` | the flags of the route that answers |

## Speed: reading the numbers

`bash scripts/e2e.sh` ends with what the requests cost:

- **Most queries per request** and **Slowest requests** list routes by their largest count and their slowest answer,
  each with the median. Queries are counted per request through a pgx tracer, so background jobs don't add to them.
- **A route that makes more queries than `test/baseline.json` allows fails the run.** Fix it, or say why on the
  item and save a new baseline with `E2E_BASELINE=write`.
- **"Slower than the baseline"** compares times. Six suites share one machine by default, so a route can look twice
  as slow in one run and not in the next. Believe a time only when it repeats with `E2E_PARALLEL=1`.
- **N+1:** `test/speed` reads each list with one entry and then with twenty. A read whose query count grows fails,
  unless it is listed in `growing` with why.
- **Slow statements:** `E2E_PARALLEL=1 E2E_SLOW_MS=10 bash scripts/e2e.sh` writes every statement over 10 ms to
  `test/slow.log`. Creating the suites' databases and migrating them is always there; anything else is a lead,
  and `EXPLAIN ANALYZE` on a copy of it says why.
- Login and setting a password are slow on purpose: hashing a password takes about 60 ms.

## Background work

- `internal/app/jobs_schedule.go` lists all background work in `app.Schedule`: a name, how long after the start it first
  runs, and how long it waits after each round. `Start` runs each entry in its own goroutine.
- Work is queued in tables, mostly by Postgres triggers, and each round claims rows with `FOR UPDATE SKIP LOCKED`, so
  several kam processes can run together. Backups claim each run in the database.
- `kam jobs` prints the schedule.
- River is gone: migration 0063 dropped its tables, and backups never held them.

## Database

Every change to the database is a migration with an owner: core's are in `internal/core/migrations`
(`NNNN_<area>_<what>.sql`, tables, functions and triggers), each integration's in its own `migrations` folder, every name
in them starting with its prefix such as `slack_`; an integration's migrations write only its own tables. `go generate ./internal/database/migrations` checks them and combines
them, core first, into the folder that `internal/database/migration` runs and records in `schema_history` with
their ways down. An integration taken out of the build keeps its tables, with its triggers on core's tables off and its
foreign keys into them kept aside in `schema_detached` until it comes back or `kam migration drop` removes it.
`TestMigrations` runs them up, down and up again, and checks that `docs/schema` describes the tables
([add-migration](../.claude/skills/add-migration/SKILL.md)). The migrations were started again (folded) at core 0024,
slack 0001 and github 0001: `kam migration rebase` moves a database the earlier migrations made onto them, after
`scripts/fold-prepare.sql`. Folding goes at the v1 release.

## Providers

Something from outside kam plugs in as a provider: one vendor, in `internal/integrations/<vendor>`, on
every extension point it serves; sign-in providers are in `internal/signin/<vendor>`. `internal/integrations/all` is the one list; `provider.Register` registers each
once at start (the server, the routes and the test support call `all.Register`), and its order is the order each point
asks its providers in. A point is a variable of `extension.Point[T]`, one in each folder of `internal/contracts/points`. A provider names its points in `About().Points`, one or several, and is
registered, mounted and scheduled once; each point's contract defines what it implements there. A provider uses only
its points, `provider`, `extension` and `outside`, never the database, a service or another provider, and nothing
outside its folder checks its kind: `internal/layout_test.go` enforces both. `contract.Run` (`test/contracts/provider`)
is the conformance test every provider runs, and `GET /api/v1/integrations` lists what registered
([add-provider](../.claude/skills/add-provider/SKILL.md)).

- **Code hosts** (`codehost.Drivers`): GitLab, Gitea and Forgejo; Gitea and Forgejo share the API client in `internal/libs/gitea`. Each gives a
  `codehost.Driver`: its kind and name, how to open a host, whether a host of its kind (and of no other) answers at an
  address, and how to read the address of a file. `Open`, `Detect`, `ReadLink`, the Pilot settings and the API's enums
  (`enum:"@codehost"`, `enum:"@codehost-connected"`, read by `base.EnumValues`) ask it. The database keeps the kind as
  text (0065).
- **AI models** (`ai.Models`): Claude, OpenAI and Google Gemini (the Gemini API with a key, over plain HTTP), each an
  integration; `internal/libs/openaicompat` is the adapter for services of the Chat Completions format. Pilot (`internal/core/pilot/engine`) builds a turn and
  asks the providers in the admin's order; it imports the `ai` contract only, and a provider sees only what Pilot sends.
  Golden files in `test/contracts/inference/testdata/golden` pin every request they send. The database keeps the kind as
  text (0066).
- **Sign-in** (`auth.Drivers`): OpenID Connect, Google and GitHub, in `internal/signin`; `openid` is the
  OpenID Connect adapter the first two share. An `auth.Driver` opens a provider, settles what it decides itself (issuer,
  scopes, the domains or organizations people come from), and says whether an admin sets it up as OpenID Connect,
  which can sign people in again, follow their session and sign them out there. The database keeps the kind as text
  (0067). GitHub for sign-in and GitHub for code are separate providers: a kind is unique per point.
- GitHub's code host, with its App, webhooks, accounts and job, is the integration `internal/integrations/github`. It
  is a code host like the others, at github.com or a GitHub Enterprise server, with `Open`, `Detect` and a row in
  `code_hosts`; that row is marked `app`, because its way in is the App and not an admin's account (`Driver.AppAccess`).
  The integration tells core the App's installation and the host's address with `codehost.Core.SetSite`, which keeps
  them in `code_host_apps` that core's trigger turns into the host's row (0022), and its people's logins with
  `SetPersonLogin` and `RemovePersonLogin`, kept in `code_host_logins`, each in the transaction of its own write. Its routes,
  webhooks, job, tables and secrets come through `provider.Plug`, which each kam builds with `codehost.Core` from `core/codehosts`; core
  reaches it only as a `codehost.AppAccess` and answers it as `codehost.Core`.
- **Discussion** (`discussion.Drivers`): Slack is the discussion integration, in `internal/integrations/slack`, with its Block Kit, mrkdwn and Web API
  helpers in `internal/libs/slack`, and all of Slack in
  kam. It connects the workspace (the app and its settings, sign-in with Slack and people's own Slack accounts),
  answers what Slack sends (`/kam`, mentions and direct messages, buttons, menus and forms) as kam's Slack bot, shows
  the bot's replies and cards, delivers notifications (as a channel on `notification.Channels`) and the changes of items to
  their linked threads, fetches the files people keep in a job of its own, and answers the web app's addresses about
  an item's Slack threads. Its store reads and writes only its own `slack_*` tables (`TestProviderQueriesUseOwnTables`).
  - **The rules that read a message** are a library, `internal/contracts/kit/commands` (no AI, and nothing of kam's data:
    `TestMisplaced`), which the provider calls itself with what it read with the person's rights.
  - **`pilot.Core`** (`internal/contracts/points/pilot`) is Pilot, which the bot asks only for what its rules cannot read: the
    person's `pilot.Asker`, `pilot.Service` and counting the bot's use. `core/pilot` answers it on the point
    `pilot.Surfaces`.
  - **Host services** (`internal/contracts/host`) are everything else the provider asks of core, in its `Plug.Host`.
    What applies a person's rights is reached only through `Plug.Host.As(person)`, bound once to the person of kam
    behind the request (the member who wrote or pressed, or the person a job stored), so no call after it can name
    someone else or nobody; bound to nobody, every call is `host.ErrNoActor`. Bound: `People`, what the person may do;
    `Items`, the work items as they may read and choose them; `Edits`, changing them and undoing their own changes
    through `items.Undo`, the one undo of item changes, which Pilot's undo also ends in; `Files`, attaching a stored
    file; `Reminders`, their own; and `Discussions`, the conversations of the service linked to work items.
    Directly on `Plug.Host`, what applies no one's rights: `host.People`, who people are (the provider knows from its
    store whose Slack account a member is), `host.Items`, an item's key and the validations of fields, `host.Files`,
    storing files, `host.Brand`, the icon of this kam, and `host.Discussions`, counting the provider's.
    `core/host` answers them, built on the services of items, files, reminders and `core/discussions`, with
    the rights checked in SQL as for the web app.
  - **Units of work** are core's: `Plug.Host.InTx` begins one transaction, runs the provider's function with a
    `host.Tx`, and commits when it answers nil or rolls back on an error or a panic; `Tx.InTx` is a part of it that
    can fail alone. Outside a unit, `Plug.Host.As` gives lookups only, which hold nothing. In a unit, `Tx.As` gives
    them reading in the unit, with what changes or locks: `Edits`, `Items.WritableItem`, `Files`, the changes of
    `Reminders` and of `Discussions`; `Tx.People` keeps a sender as they are until the unit ends, and
    `Tx.Discussions` archives the provider's channels when it is removed or its workspace replaced. `Tx.Tx` is the one transaction the contract names, for the
    provider's own queries and the point contracts that take one (`notification.Core`, `codehost.Core`). Every unit
    is marked as the provider's, so what it changes in work items shows as made in that service. The provider calls
    its outside service before or after a unit, never inside it.
  - **Discussions** are core's (`core/discussions`): the channels of a provider that kam knows of, which channel,
    thread or message of one is linked to which item, the subscriptions that post an item's changes in a channel or
    a linked thread as the person who turned them on, and the changes that wait for one, queued by core's trigger on
    item activities. A core job hands them to the provider's `discussion.Driver.Post`, `PostCard` and `Update`, which
    only deliver and say delivered, gone or failed; core keeps the retries, stops the subscription of a place that is
    gone, and drops waiting posts on an undo.
  - **Stored messages**: a channel's `sync` is off, thread or channel. The provider hands over new, edited and
    deleted messages and who joined and left (`host.Discussions`), and core stores them only where sync asks for it,
    with likely secrets left out. Two core jobs bring in earlier messages (`Driver.History`) and, every hour, remove
    messages older than the channel keeps and confirm members and channels (`Members`, `Channel`). Every read takes
    the person and applies one rule: only a member of the channel reads it, through an account of the provider that
    is linked to them or because they were added in kam. A provider's member list not confirmed for a day counts as
    empty while it is connected. The Discussions page, an item's linked threads and Pilot have no other way to the
    rows.
  - **Archived channels** are read-only: by hand, or with every channel that holds messages when the provider is
    removed or its workspace replaced (`Tx.Discussions().Archive`), which also marks them unreachable; channels
    without messages go. Their members are frozen. A place the provider names is the channel that is not archived, or
    the one archived by hand, so a link into that one makes no second row. One comes back when sync is turned on
    while the same workspace reaches it, or with its sync off when an item is subscribed to it or someone who may
    edit an item linked there restores it. Subscriptions stay while it is archived and nothing waits for it;
    when it is back, the items' cards there are brought up to date once.
  - **Pilot** reads the messages with `search_discussions` and `read_discussion`
    (`core/pilot/engine/discussions.go`), as the asker. Pilot does not import `core/discussions`: `core/services`
    hands it an `engine.Discussions` built on what that area offers in `service_shared.go`. The tools refuse where
    others read the answer (a comment, a summary) and in a reminder's run. What they read of another channel than
    the one the question was asked in is private context, so the answer is shown to the asker alone, also when a
    collector or a sub session read it.
  - **Hooks**: a `discussion.Driver` gives core `Post`, for the changes it delivers. The provider itself says whether it is
    connected (`provider.Connector`, for the first steps of setup), passes on a reaction made in kam (`discussion.Reactor`)
    and removes a deleted person (`provider.PersonRemover`), as every provider that keeps something of people does,
    GitHub's included: deleting an account, or a machine account, asks each of them in core's transaction. No
    integration has a trigger on core's tables (`TestProviderTriggersOnlyOwnTables`): what must follow a change of
    core's rows, core does and asks the provider for; what must follow a change of a provider's rows, the provider
    tells core through its point's core in the same transaction (`rules.CheckFunctions`).
  - **Item routes**: `provider.Addressed.ItemRoutes` adds addresses below `/api/v1/projects/:key/items/:item`, with the
    middleware of every project route. Slack's `slack-threads` and `slack-messages` are there; they read the item's
    links and activity through the host services, which check what the person may do with the item.
- **Pilot surfaces** (`pilot.Surfaces`, `internal/contracts/points/pilot`): a place where people talk with Pilot. Core's
  own are web chats, comments, summaries and reminders; Slack declares its own. A surface says what it can show and
  posts Pilot's answers; core keeps each session's place and each message's origin as the provider's own JSON and
  never looks inside.
- **Notification channels** (`notification.Channels`, `internal/contracts/points/notification`): the inbox, email and web push are
  channels of core, each in `internal/core/notifications/channels/<name>`, and Slack registers one from its integration.
  A channel declares its name, its timing (the least minutes of a bundle, how long it gathers, whether it bundles per
  item or all together, the digests it offers), its default rules, whether everyone's reminders go through it by
  default, `Ready` and how it sends. No migration makes a channel's rows: at start-up core copies the timing into the
  channel's row of `notification_channels`, which the database functions read, gives a new channel its settings for
  everyone and its default rules, hides the row of a
  channel no longer registered and drops what waited in it, and shows one that comes back again with what people had set. Core hands a channel only the
  notices the person may still read, as `notification.Notice`; the channel words them itself and answers sent, later or
  failed for good, and keeps its own retries. Root turns each channel but the inbox on or off for everyone. Nothing in
  notifications calls AI (`TestLayout`).
- **Inbox kinds** (`inbox.Kind`, `internal/core/inbox/kind.go`): the inbox is one table, `inbox_entries`, whose entries
  are of a kind with one reference column each (`item_activity_id`, `reminder_run_id`). The inbox picks a page by
  time and id; each kind then says what its entries show and checks who may see them, and does what follows a mark
  (an item entry marks its change seen on boards). The item kind is the inbox's own; the reminders area offers the
  reminder kind, registered in `core/services`. Web, Pilot and MCP read the one list, with one cursor.
- **Note kinds** (`notifications.NoteKind`, `internal/core/notifications/service_notes.go`): one queue,
  `notification_deliveries`, a row per inbox entry and channel, holds what still has to go out of every kind. Item
  changes are queued by the person's rules and quiet hours, gathered and bundled. Any other kind is a note: its area
  picks the channels and the time and queues the entry with `notifications.SendEntry`, and the notification round
  sends each one as a message of its own through the channel's `SendNote`, asks the kind for the note, and reports to
  the kind a channel's note or a delivery that was not delivered. Quiet hours never hold a note. The reminders area
  offers the reminder kind (`reminders.NoteKind`), registered in `core/services`. Both kinds share the growing wait
  between tries, `alerted`, and a give-up after `notifications.GiveUpAfter` tries.
- **The cores of its points** are in `provider.Plug.Cores`: `App.Plug` (`internal/core/app`) hands a provider the core
  of each point it names and nothing else, as each point's own type, from what its service answers (`App.Cores`, set
  by `services.New`). The provider takes each out with `provider.CoreOf[pilot.Core](p)` or
  `provider.CoreOf[codehost.Core](p)`, which stops at once if the Plug hands none of that type.
- **The host services** are in `provider.Plug.Host`, the same typed `host.Services` for every provider, from
  `core/host` (`App.HostServices`, set by `services.New`). Which provider may ask which is the allow-list `hostGrants`
  in `internal/layout_test.go`: `TestProviderAsksGrantedHosts` fails when a provider asks one it is not given, a bound
  one as `As.<service>`, from `Plug.Host.As` or `Tx.As`. `TestHostActsOnlyThroughHandle` keeps the acting person
  out of every method of `contracts/host`: a parameter named `person`, `actor` or `by` fails it, and one about whom the
  call is about is named for who that is (`sender`, `assignee`, `people`). `TestHostWorkOwnsTheTransaction` keeps
  `pgx.Tx` out of the contract but `Tx.Tx`, and `TestUnitOfWorkCallsNoService` keeps a request to an outside service
  out of a function literal that a unit runs (it does not follow calls into other functions).

`internal/core/services` builds every service once; the handlers and the background jobs take theirs from
`services.Core`.

Anything sensitive, such as adding a way into an account, asks `base.RecentProof` first: `access.StepUp` lets in a
session that signed in or proved it is the person in the last 10 minutes, and otherwise the answer is 403 with
`prove`, which makes the web app ask. No feature picks its own window.
