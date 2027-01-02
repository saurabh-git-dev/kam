---
name: add-provider
description: How to add an integration to kam on the provider mechanism, such as a code host or an AI model. Use before adding a vendor under internal/integrations, internal/signin or internal/imports, or touching internal/contracts/provider.
---

# Add a provider

An integration is one vendor, `internal/integrations/<vendor>`, on every extension point it serves: Slack is chat,
notifications and kam's Slack bot in one. Sign-in providers are apart, in `internal/signin/<vendor>`, even for a
vendor that is also an integration, such as GitHub, and so are importers of work items, in `internal/imports/<name>`.
Code that talks to the vendor and knows nothing of kam goes in
`internal/libs/<name>`, which two integrations can share (`libs/gitea` for Gitea and Forgejo).

1. **Pick the points.** A provider serves every point it names in `About().Points`, one or several: a vendor that is
   a code host and a chat service is one provider on both. Each point's contract, one folder of
   `internal/contracts/points`, defines what a provider implements there, and `internal/contracts/kit` holds the
   libraries a provider may import; core only lets a provider claim several. Today: `codehost` (implement `codehost.Driver`, and `codehost.Host` and `codehost.Code` for
   what it opens) and `ai` (implement `ai.Model`). The existing providers of the point are the
   examples: `integrations/gitlab`, `integrations/openai`. Sign-in is the point `auth` (implement
   `auth.Driver`, as `auth/providers/oidc` does), separate from code hosts even for the same vendor. Chat services outside kam are
   the point `discussion` (implement `discussion.Driver`, as `integrations/slack` does). Importers are the point `importer`
   (implement `importer.Importer`, as `imports/jira` does): its `Open` checks the fields it needs and gives a source that
   only reads; `internal/core/imports` runs the import. One that reads a file sets `File` and says with `Reads` which
   files, and a table with columns to choose is a `Tabular` source, as in `imports/csv`. An importer that reads people's logins at a code host names
   that host's kind in `Accounts`. Notification channels are the point
   `notification` (implement `notification.Channel`, see [A notification channel](#a-notification-channel)). A discussion provider answers all that its
   service sends, its bot's messages included, reads a message with the rules of `internal/contracts/kit/commands`, asks
   `pilot.Core` for Pilot as a service, and the host services of its Plug for the work items, never an area of
   `internal/core`.
2. **Write the package.** A `Provider` with `Kind()` (lowercase letters and digits; it names its secrets, errors and
   tables), `About()` (its name and points, such as `Points: []string{codehost.Drivers.Name}`) and `Register(*provider.Plug)`,
   which gives each of its points its implementation: `codehost.Implement(Driver)` or
   `ai.Models.Implement(kind, p)`. A kind is unique on each point; the same kind on two points is one provider
   on both, or a provider for each where AGENTS.md keeps them apart (sign-in). Calls go out through
   `outside` or the HTTP client in the settings, never a client of its own.
3. **Use only what it is handed.** A provider imports its points, `provider`, `extension`, `outside` and `support`, and
   the libraries in `internal/libs`. Never the database, `core/app`, an area of `internal/core` or another
   provider: `internal/layout_test.go` fails when it does (the plan's §4.3).
4. **No kind checks anywhere else.** Nothing outside the provider's folder says `if kind == "<vendor>"`: names,
   enums (`enum:"@codehost"`, `enum:"@ai"`), the Pilot settings and the rights to integration errors ask the
   registry. A difference between vendors is a field of the point's interface, such as `ai.Model.Fixed`.
5. **List it once** in `internal/integrations/all/all.go`. The order there is the order the point asks its providers in.
6. **Test it.** `contract.Run(t, New())` (from `test/contracts/provider`) in its `contract_test.go` checks what
   kam relies on for every provider of each point it names; `internal/layout_test.go` fails without that file. Its end-to-end
   tests go in `test/integrations`, against a fake in `test/fakes`. Test the vendor's own answers with `httptest`
   beside it. An AI provider's requests are pinned by golden files in `test/contracts/inference/testdata/golden`:
   a change to them needs a reason, and a change of model needs the evals in `test/evals`.
7. **Its own tables** are migrations in its `migrations` folder, every name starting with its kind and `_`
   ([add-migration](../add-migration/SKILL.md)). Core keeps kinds as text; the provider checks its own values in Go.
   The web app shows it from `ui/src/providers/<point>/<kind>`.
8. **Regenerate** the web app's client with `pnpm generate` in `ui/` (the add-feature skill, step 4): the enums change.
   `GET /api/v1/integrations` lists the new provider by itself.
9. **Check:** a person without access sees nothing of what it brings, and nothing it stores holds a secret.

A provider with addresses, webhooks or jobs of its own gets them through what each kam hands it in `provider.Plug`, as
GitHub's code host does in `internal/integrations/github` and Slack in `internal/integrations/slack`:

- **Core:** `Plug.Cores` are what its points ask of core, one for each of its points that has one. Take each out
  once, in the provider's `NewService`, with `provider.CoreOf[pilot.Core](p)` or `provider.CoreOf[codehost.Core](p)`: it is
  typed, and stops at once if the Plug hands none of that type. `core/app` builds the Plug (`App.Plug`); the point's
  area in `internal/core` (`core/pilot`, `core/codehosts`) answers its core, listed in `App.Cores` by `services.New`.
- **Host services:** `Plug.Host` holds the services of `internal/contracts/host` that core offers every provider,
  whatever its points, answered by `core/host` (`App.HostServices`). Whatever applies a person's rights is reached
  only through `As(person)`: bind the person of kam behind the request once; bound to nobody, each call is
  `host.ErrNoActor`. Where a function acts for two people, give it two handles, named for who they are. A job that acts
  for a person it stored binds that person.
  - **Lookups** come from `p.Host.As(actor)` outside any transaction: `People` (what they may do), `Items` (read and
    choose), `Reminders` (read one) and `Discussions` (which conversations are linked). They hold nothing.
  - **Changes and locks** run only in a **unit of work**, which core begins and ends: `p.Host.InTx(ctx, func(work
    host.Tx) error { ... })` commits when the function answers nil and rolls back on an error or a panic.
    `work.As(actor)` gives every lookup, reading in the unit, and what changes or locks: `Edits` (change and undo),
    `Items.WritableItem` (lock), `Files` (attach), `Reminders` (change) and `Discussions` (link, unlink,
    updates, share). `work.People()` and `work.Discussions()` are the services of no person in the unit
    (a sender kept as they are until it ends; clearing the provider's conversations). `work.InTx` is a part that can
    fail alone, undone with the unit. `work.Tx()` is the one transaction, for the provider's own queries and the point
    contracts that take one. What a unit changes in work items shows as made in the provider's service.
  - **No network call inside a unit:** read from the outside service before `InTx` and answer after it, so the
    transaction is not held open while it answers (`TestUnitOfWorkCallsNoService`, which reads only the literal).
  On `Plug.Host` itself is only what applies no one's rights: who people are, an item's key and the validations,
  storing files, the brand, and counting the provider's conversations. A provider asks only those that `hostGrants`
  in `internal/layout_test.go` gives it, a bound one as `As.<service>` (`TestProviderAsksGrantedHosts`); add it there
  when it needs one. A new host method takes no parameter named `person`, `actor` or `by`
  (`TestHostActsOnlyThroughHandle`): if its query checks someone's rights, it goes in an `Acting` interface; if it
  writes or locks, in the one `work.As` gives. No host method takes a `pgx.Tx` (`TestHostWorkOwnsTheTransaction`).
  The conformance test hands none.
- **Addresses:** `provider.Addressed`, mounted once however many points the provider has, in the area of the first
  of them with controllers in core, else under its own kind. `Hooks` adds webhooks below `/api/webhooks`, signed; `Routes` adds a person's own
  account below `/integrations/<kind>/account` and the settings below `/integrations/<kind>`, for who may manage
  integrations; `ItemRoutes` adds addresses about one work item below `/api/v1/projects/:key/items/:item`, with the
  middleware of every project route (add nothing there when it has none). They are declared like every route (the
  add-route skill), and `Web` holds the helpers of a handler. A handler about an item asks the point's core what the
  person may do with it before it reads its own tables.
- **Jobs:** `provider.Scheduled`. Its jobs run on the one schedule in `internal/app` and are listed by `kam jobs`.
- **People:** `provider.PersonRemover`, for a provider that keeps something of people. Deleting an account asks it to remove
  what it keeps of the person in core's transaction, with its Plug; it never uses a trigger on core's `people` for this.
  `provider.Connector` says whether its service is connected, for the first steps of setup. A migration of the
  provider makes no trigger on a table that is not its own (`TestProviderTriggersOnlyOwnTables`): what must follow a
  change of core's rows, core does and asks the provider for, as here. The other way round, when a write of the
  provider's own rows must change core's, the provider calls its point's core in the same transaction (such as
  `notification.Core.SetAccount` or `codehost.Core.SetSite`); no function of its migrations writes core's tables
  (`rules.CheckFunctions`).
- **Tables:** its own queries in `queries/*.sql`; `go generate ./...` writes their Go beside them (`*.gen.go`, gitignored), on
  `Plug.DB`. They touch only its own tables, never core's nor a view over them
  (`TestProviderQueriesUseOwnTables`). What it links to items it asks the point's core for, through `Plug.Cores`. Where it writes its own rows and
  core's together, the core method takes its `pgx.Tx`.
- **Secrets:** `Plug.Secrets`, with `Plug.SealScope` in each scope, so what was sealed before still opens.

## A discussion provider

Implement `discussion.Driver` and register it with `discussion.Implement`, as `integrations/slack` does. It is all of its service
in kam:

- **What it owns:** the connection and its settings, people's own accounts there, what the service sends (commands,
  events, buttons and forms, each a signed hook), the bot's replies and cards there, the delivery of what core hands it
  (notifications, an item's changes for a linked conversation), and its own background work, such as fetching the
  files people keep, in its jobs. Its store knows whose account a member of the service is.
- **Reading a message** with the rules of `internal/contracts/kit/commands` (no AI), which it calls itself, with its own
  name where the rules name the service, after turning its markup into plain text (`commands.Member` for a mention).
- **Everything else through core**, with the person of kam: through the host services, whether they are active and
  what they may do, the work items (find, create, change, comment, move), the conversations linked to them
  (`Discussions`: link, unlink, updates, share a comment), storing files, their reminders and the icon of this
  kam; through `pilot.Core`, Pilot when the rules cannot read a message. Never
  an area of `internal/core` or the database.
- **Hooks:** every field of `discussion.Driver` but `ID` and `Name` is optional, and core asks each one that is set:
  - `Post` delivers an item's changes into a channel or a thread and answers the key of the message it posted, with
    delivered, gone or failed; core decides what and when, retries, and stops the subscription when it is gone. A
    change with `UnderCard` is a reply under the item's card, which names the item already.
  - `PostCard` and `Update` post an item's card in a channel it is subscribed to and change it in place; `Self` is
    the app that wrote them.
  - `Places` lists the channels it can post in and the person can see, each with `Private` when only its members see
    it; `Channel` reads one channel as it is now, with its `Workspace` and whether it is unreachable; `Members` is a
    channel's full list; `History` is a page of earlier messages; `File` opens one file of a message;
    `Link` is the address of a channel, thread or message; `Announce` posts the notice that a
    thread's sync or a subscription was turned on or off.
  - Nothing is posted about the sync of a whole channel. A notice that a thread is synced says `Notice.Text()`, one short line, and offers to turn it off where the service has
    buttons: the press stops the sync through `Discussions.Unlink`, as the person who pressed, and changes the notice itself. When sync is turned off in kam, core hands
    `Announce` the notice's message in `place.Message`, found among the stored messages by `Notice.Start()`, and the
    provider changes that message and posts nothing new. A provider that syncs a thread says so there itself, once
    its unit of work is committed.
  - A reaction made in kam, whether it is connected and forgetting a deleted person are the provider's own
    (`discussion.Reactor`, `provider.Connector`, `provider.PersonRemover`).
- **What it hands core** (`host.Discussions`, with no person's rights): `Synced` asks whether a message that comes in
  is stored, `SaveMessages` and `DeleteMessage` follow new, edited and deleted messages, `AddMember`, `RemoveMember`
  and `SetMembers` follow who is in a channel. In a unit of work, `SetPerson` says which kam person owns an account,
  wherever the provider links or unlinks one, and `Archive` is for when the provider is removed or its workspace
  replaced: channels with stored messages become read-only, the others go. Core scrubs secrets, applies the channel's
  sync and decides who may read; the provider never reads the stored messages back.
- **A message's text is Markdown** in kam's own form (`host.DiscussionMessage.Text`), for every provider: it converts
  its service's markup, escapes what was typed and Markdown would read as a mark, and writes a mention as the plain
  name (`@Meera`), never as a person of kam. New messages, edits and `History` go through the same conversion, so a
  channel brought in again reads the same. The web app shows it in a safe subset, and Pilot reads the same text.
- **A message's files** are in `host.DiscussionMessage.Files`, never in its text, for new messages, edits and `History`
  alike: a `Key` by which `File` finds the file again, the name, the size and media type where the service says them,
  and `Gone` when there is nothing to fetch. Core decides which ones are kept and asks `File` for one at a time from a
  job. `File` answers the content, which core closes and limits while it reads; `Gone` when the service no longer has
  it; or `Wait` when the service asks to slow down, which counts as no attempt. Any other failure is an error, and
  core tries a few times more. A driver with `History` has `File` too, which the contract test checks.
- **One kind for all of it:** the provider's Pilot surface has the same kind as its driver, and the place key of a
  question starts with the channel's key (`C1/T1`). Core tells by that whether an answer read the channel it was
  asked in.
- **Item routes** in `ItemRoutes`, such as Slack's linked threads of an item. The host services it reads them through
  check whether the person may read or edit the item.

## A notification channel

Implement `notification.Channel` (`internal/contracts/points/notification`) and register it with `notification.Channels.Implement(kind, Channel)`,
naming `notification.Channels.Name` in `About().Points`, as Slack does in `integrations/slack/notify_send.go`. The
inbox, email and web push are channels of core in `internal/core/notifications/channels/<name>`, registered the same way.

- **What it declares:** its `Name`, `NeedsAccount` (a linked account of the person), its `Timing` (`LeastMinutes` of a
  bundle, 0 to allow right away; `Gather`, how long it waits for more; `Bundle`, per item or all together; the
  `Digests` it offers; `Expire`), its `Defaults` (the rules everyone starts with) and `Ready` (whether it is set up, such
  as Slack connected). Core copies the timing into the channel's row of `notification_channels` at start-up; nothing
  else of the channel is in core's code.
- **Its rows:** core makes them. At start-up `SyncChannels` writes the channel's row and, for a channel it has not
  seen, the settings for everyone (with `DefaultReminders`) and the `Defaults` rules. An integration's migrations never
  write core's tables. Whom the channel can reach it tells core with `notification.Core.SetAccount` and
  `RemoveAllAccounts`, in the transaction that changes its own accounts. A channel whose provider is no longer registered is hidden at start-up; registered
  again, it is shown again with the rules people had set. Core never deletes them.
- **Sending:** `Send` gets a `notification.Batch` (the person, the notices they may still read, the attempts so far, and
  whether it is a bundle) and words the notices itself; it answers `notification.Sent()`, `notification.Later(after, err)` or
  `notification.Failed(err)`. Retries are its own: core only records the outcome. A channel that delivers by itself, as web
  push does, gives `Deliver` and asks the point's core (`notification.Core`) for what it needs.
- **Never AI:** `internal/layout_test.go` keeps `contracts/points/notification`, `core/notifications` and channel code away from
  Pilot and the AI contracts. A channel never reads items itself; core rechecks access before it hands notices over.
