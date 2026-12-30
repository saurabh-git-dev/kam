---
name: naming
description: How to name a variable, function, method, type, file, package, query or migration in kam. Use before adding or renaming any of them, and when reviewing a change.
---

# Naming

A name says what the thing is or does, in the project's own words, so that a reader needs no comment to follow the
code that uses it. Pick it before you write the body: if no plain name fits, the thing probably does two jobs.

## In every name

- **Use the words of [AGENTS.md](../../../AGENTS.md):** session, not chat; Pilot, not bot; code host, external
  conversation, notification account. One idea has one word everywhere, from the table to the type to the page.
- **Plain verbs that say the effect:** `Set`, `Remove`, `Add`, `Delete`, `List`, `Get`, `Update`, `Sync`. Not
  `Know`, `Keep`, `Tell`, `Forget`, `Handle`, `Process`, `Do`, `Manage`, which hide what changes: `InTx`, not `Do`;
  `RemovePerson`, not `Forget`.
- **Name the thing, not the caller or the moment:** `SetSite`, not `appToldSite`; `addGitHubCodeHostRows`, not
  `githubToldCore`. Avoid names that tell a story (`whoWeReach`, `whatWaits`).
- **No vague nouns on their own:** `data`, `info`, `item` (unless it is a work item), `stuff`, `helper`, `util`,
  `manager`, `thing`, `obj`.
- **Pairs match:** `SetPersonLogin` and `RemovePersonLogin`, `Add…` and `Delete…`. Don't pass a blank value or a flag to
  mean the opposite action; give that action its own name.
- **The scope decides the length:** a loop index or a short-lived value can be `i`, `row`, `q`, `tx`. A package-level
  name, an exported one or a field says in full what it holds: `installationID`, not `inst`.
- **Booleans read as a question:** `installed`, `canActivate`, `hasAccount`. Not `flag`, `status`, `check`.
- **Units and kinds in the name when they are not in the type:** `timeoutSeconds`, `expiresAt`, `personID`.

## Go

- Follow Go's own style: `MixedCaps`, initialisms in one case (`ID`, `URL`, `HTTP`), no `Get` on plain getters, and no
  stutter with the package (`codehost.Core`, not `codehost.CodeHostCore`).
- **Packages** are one lowercase word with no underscores, named after what they hold: `codehosts`,
  `notifications`, `externalconversations`. Never `common`, `shared`, `misc`, `utils`. Contracts are singular
  (`points/codehost`), core areas plural (`core/codehosts`).
- **Receivers** are one or two letters of the type: `s Service`, `c appCore`, `h handlers`.
- **Errors** start with `Err` (`ErrNotInstalled`). Test helpers say what they set up (`startTestSession`,
  `addGitHubCodeHostRows`).

## Files

- Name a file after what it holds, in lowercase with underscores: `notification_accounts.go`, `code_host_site.go`.
  Follow the area's pattern (`routes.go`, `handlers_*.go`, `service_*.go`, `queries/*.sql`, see
  [add-feature](../add-feature/SKILL.md)).
- A test file is named after what it tests: `slack_accounts_core_test.go` tests Slack's accounts in core.
- Not `core_writes.go`, `stuff.go`, `new.go` or `helpers.go`.

## SQL

- **Queries** are a verb and the rows: `UpsertCodeHostSite`, `DeleteChannelAccounts`, `ListProjectRepositories`.
- **Tables** are plural nouns with the owner's prefix (`slack_account_links`, `code_host_logins`); columns are
  singular and snake_case, ids end in `_id`, times in `_at`.
- **Migrations** say what they do: `0004_github_drop_code_host_triggers.sql`, not `0004_github_site_by_core.sql`
  ([add-migration](../add-migration/SKILL.md)).

## UI

- Components are `PascalCase` nouns (`ProjectPicker`); hooks start with `use`; handlers start with `on` in props and
  `handle` inside the component. File names follow the component's name.

## Before you commit

Read every new or renamed name in the diff once, without its body. Rename any whose meaning you had to look up.
