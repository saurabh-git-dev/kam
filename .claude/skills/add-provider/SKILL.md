---
name: add-provider
description: How to add an integration to kam on the provider mechanism, such as a code host or an AI model. Use before adding a vendor under internal/integrations or internal/signin, or touching internal/contracts/provider.
---

# Add a provider

An integration is one vendor, `internal/integrations/<vendor>`, on every extension point it serves: Slack is chat,
notifications and kam's Slack bot in one. Sign-in providers are apart, in `internal/signin/<vendor>`, even for a
vendor that is also an integration, such as GitHub. Code that talks to the vendor and knows nothing of kam goes in
`internal/libs/<name>`, which two integrations can share (`libs/gitea` for Gitea and Forgejo).

1. **Pick the points.** A provider serves every point it names in `About().Points`, one or several: a vendor that is
   a code host and a chat service is one provider on both. Each point's contract defines what a provider implements
   there; core only lets a provider claim several. Today: `codehost` (implement `codehost.Family`, and `codehost.Host` and `codehost.Code` for
   what it opens) and `inference` (implement `inference.Model`). The existing providers of the point are the
   examples: `integrations/gitlab`, `integrations/openrouter`. Sign-in is the point `auth` (implement
   `auth.Family`, as `auth/providers/oidc` does), separate from code hosts even for the same vendor. Chat services are
   the point `chat` (implement `chat.Family`, as `integrations/slack` does). A chat provider answers all that its
   service sends, its bot's messages included, and asks `chat.Core` for the rest: the rules that read a message,
   Pilot AI as a service, and the work items, never an area of `internal/core`.
2. **Write the package.** A `Provider` with `Kind()` (lowercase letters and digits; it names its secrets, errors and
   tables), `About()` (its name and points, such as `Points: []string{codehost.Families.Name}`) and `Register(*provider.Plug)`,
   which gives each of its points its implementation: `codehost.Implement(kind, Family)` or
   `inference.Models.Implement(kind, p)`. A kind is unique on each point; the same kind on two points is one provider
   on both, or a provider for each where AGENTS.md keeps them apart (sign-in). Calls go out through
   `outside` or the HTTP client in the settings, never a client of its own.
3. **Use only what it is handed.** A provider imports its points, `provider`, `extension`, `outside` and `support`, and
   the libraries in `internal/libs`. Never the database, `core/app`, an area of `internal/core` or another
   provider: `internal/layout_test.go` fails when it does (the plan's §4.3).
4. **No kind checks anywhere else.** Nothing outside the provider's folder says `if kind == "<vendor>"`: names,
   enums (`enum:"@codehost"`, `enum:"@inference"`), the Pilot settings and the rights to integration errors ask the
   registry. A difference between vendors is a field of the point's interface, such as `inference.Model.Fixed`.
5. **List it once** in `internal/integrations/all/all.go`. The order there is the order the point asks its providers in.
6. **Test it.** `contract.Run(t, New())` (from `test/contracts/provider`) in its `contract_test.go` checks what
   kam relies on for every provider of each point it names; `internal/layout_test.go` fails without that file. Its end-to-end
   tests go in `test/integrations`, against a fake in `test/fakes`. Test the vendor's own answers with `httptest`
   beside it. An AI provider's requests are pinned by golden files in `internal/core/pilot/assistant/testdata/golden`:
   a change to them needs a reason, and a change of model needs the evals of design §11.
7. **Its own tables** are migrations in its `migrations` folder, every name starting with its kind and `_`
   ([add-migration](../add-migration/SKILL.md)). Core keeps kinds as text; the provider checks its own values in Go.
   The web app shows it from `ui/src/providers/<point>/<kind>`.
8. **Regenerate** the web app's client with `pnpm generate` in `ui/` (the add-feature skill, step 4): the enums change.
   `GET /api/v1/integrations` lists the new provider by itself.
9. **Check:** a person without access sees nothing of what it brings, and nothing it stores holds a secret.

A provider with addresses, webhooks or jobs of its own gets them through what each kam hands it in `provider.Plug`, as
GitHub's code host does in `internal/integrations/github` and Slack in `internal/integrations/slack`:

- **Core:** `Plug.Cores` are what its points ask of core, one for each of its points that has one. Take each out
  once, in the provider's `Bind`, with `provider.CoreOf[chat.Core](p)` or `provider.CoreOf[codehost.Core](p)`: it is
  typed, and stops at once if the Plug hands none of that type. `core/app` builds the Plug (`App.Plug`); the point's
  area in `internal/core` (`core/chat`, `core/codehosts`) answers its core, listed in `App.Cores` by `services.New`.
- **Addresses:** `provider.Addressed`, mounted once however many points the provider has, in the area of the first
  of them with controllers in core, else under its own kind. `Hooks` adds webhooks below `/api/webhooks`, signed; `Routes` adds a person's own
  account below `/integrations/<kind>/account` and the settings below `/integrations/<kind>`, for who may manage
  integrations; `ItemRoutes` adds addresses about one work item below `/api/v1/projects/:key/items/:item`, with the
  middleware of every project route (add nothing there when it has none). They are declared like every route (the
  add-route skill), and `Web` holds the helpers of a handler. A handler about an item asks the point's core what the
  person may do with it before it reads its own tables.
- **Jobs:** `provider.Scheduled`. Its jobs run on the one schedule in `internal/app` and are listed by `kam jobs`.
- **Tables:** its own queries in `queries/*.sql`; `go generate ./...` writes their Go beside them (`*.gen.go`, gitignored), on
  `Plug.DB`. They touch only its own tables, never core's nor a view over them
  (`TestProviderQueriesUseOwnTables`). What it links to items it asks the point's core for, through `Plug.Cores`. Where it writes its own rows and
  core's together, the core method takes its `pgx.Tx`.
- **Secrets:** `Plug.Secrets`, with `Plug.SealScope` in each scope, so what was sealed before still opens.

## A chat provider

Implement `chat.Family` and register it on `chat.Families`, as `integrations/slack` does. It is all of its service
in kam:

- **What it owns:** the connection and its settings, people's own accounts there, what the service sends (commands,
  events, buttons and forms, each a signed hook), the bot's replies and cards there, and the sending of what core queues
  for it (notifications, thread posts, files), each a job of its own or a hook core runs. Its store knows whose account
  a member of the service is.
- **Everything else through `chat.Core`**, with the person of kam: whether they are active and what they may do, the
  work items (find, create, change, comment, move), the notifications and thread posts to send and finishing them,
  storing files, the rules that read a message (`internal/core/chat/intent`, no AI), and Pilot AI when the rules cannot read one. Never an area of `internal/core`
  or the database.
- **Hooks** on its `chat.Family`, for what core starts: `FetchFile` (core's file work), `Connected` (the delivery
  settings) and `Forget` (a deleted person's accounts, in core's transaction).
- **Item routes** in `ItemRoutes`, such as Slack's tracked threads of an item. `chat.Core.ItemAccess` says whether the
  person may read or edit the item.
