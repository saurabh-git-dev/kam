---
name: add-migration
description: How to change the database of kam safely. Use before adding a table, column, function or trigger, or touching anything in internal/core/migrations, an integration's migrations or internal/database/migration.
---

# Change the database

**A new table, function or trigger is proposed and agreed first:** [propose-schema](../propose-schema/SKILL.md). Come back
here with the person's yes.

Every change to the database is a migration, and every migration has an owner:

- **Core:** `internal/core/migrations/NNNN_<area>_<what>.sql`, one numbering for all of core. The area comes first
  (accounts, apps, projects, items, externalconversations, wiki, notifications, ai, pilot, reminders, codehosts,
  webhooks, imports, backups, health), so `docs/schema/<area>.md` knows where a table belongs. Tables, functions and triggers are all migrations.
  A table in a file of another area says its own on the line before it (`-- area: projects`).
- **An integration:** `internal/integrations/<kind>/migrations/NNNN_<kind>_<what>.sql`, numbered per integration.
  Every name it makes (table, index, view, function, trigger, constraint, type) starts with `<kind>_`, such as
  `slack_`, and it writes only its own tables. Its queries in `queries/` use only its tables.
  Each of its migrations says, before `-- migrate: up`, which migration of core it runs after, by its full name:
  `-- needs: core/0024_webhooks_functions`. Write the newest of core's when you write it.

`go generate ./internal/database/migrations` checks them and copies them into the gitignored
`internal/database/migrations` folder with a manifest. They run in one order: each of core's, then the integrations'
that need it, by integration and number. So a fresh install builds an integration's tables before a later change of
core, as an upgraded one did. `go generate` fails when `-- needs` is missing, names a file core does not have or has
under another number, or goes back before what the integration's earlier migration needs. kam runs only that folder,
records each migration in `schema_history` with its way down, and refuses a file that changed after it ran (the
checksum leaves out the `-- needs` line). Before an integration's migration it checks that the one of core it needs ran,
under that name. At start-up it checks again that an integration made only names with its prefix. Taking back goes by
the order the migrations ran on that database, newest first.

**Steps:**

1. Add the next number to the owner's folder. **Never edit a file that was applied anywhere.** To change a function,
   write it again with `CREATE OR REPLACE` in a new migration, and put its earlier text in the way down.
   - **One concern per file:** a table and its indexes, a function and its triggers, or one rule change.
   - **About 150 lines at most.** Over that, split it.
2. Use this shape:

   ```sql
   -- description: What changes, in a few words
   -- migrate: up
   ...
   -- migrate: down
   ...
   ```

3. The way down must work with data in the tables. If going back would show someone more than they may see, stop with an
   error instead.
4. Anything that comes from outside keeps the visibility of its source. Add a column for it if there is none.
5. Kinds and statuses stay text, with no enum or `CHECK` on their values: the app checks them. A new provider needs no
   migration of core's.
6. **What integrations may do to core:** only foreign keys from their own tables into core's, each named with their
   prefix. They make no trigger on a table that is not their own (`TestProviderTriggersOnlyOwnTables`): what must
   follow a change of core's rows, core does and asks the provider for. They never change a table of core's, nor write
   its rows in a migration: a notification channel's row, its settings for everyone and its default rules come from
   what it declares in `notification.Channel`, which core writes at start-up (`SyncChannels`). No function of theirs that stays in place writes a
   table of core's (`rules.CheckFunctions`, run by `go generate`): when a write of their own rows must change core's,
   the Go code that writes them calls core's contract in the same transaction, as Slack does with
   `notification.Core.SetAccount` and GitHub with `codehost.Core.SetPersonLogin` and `SetSite`.
7. **Core and what an integration uses:**
   - **Renaming is fine.** The migration that renames writes again every function that names the old name, and rewrites
     the stored text that names it: `schema_history.down` and `schema_detached`, other owners' rows included, since
     nobody else can.
   - **Dropping or reshaping** goes through a migration of that integration that adapts first, with `-- needs`, and
     core's migration after it. Core never uses `CASCADE` on a table an integration points at: an integration taken
     out of the build keeps its tables, apart from core's, and must find core's as it left them when it comes back.
   - Everything pending runs in one transaction.
8. **An integration taken out and dropped** (`kam migration drop`) and added again later starts a fresh chain, needing
   today's core.
9. Run `go generate ./...`: it combines the migrations, then sqlc writes each area's `internal/core/<area>/queries/*.gen.go`
   and each integration's `queries/*.gen.go` from the queries beside them. The generated files are gitignored. sqlc is
   pinned in `go.mod` (`go tool sqlc`) and needs cgo; on Windows with MinGW the step adds `CGO_LDFLAGS=-lssp`.
10. Run `bash scripts/test-db.sh`. What it checks:
    - `TestMigrations`: a fresh install runs every migration up in their one order, all of them down to an empty
      database, and up again to the same schema and first rows. Write `docs/schema` again with
      `KAM_UPDATE_SCHEMA_DOCS=1 bash scripts/test-db.sh -run TestMigrations ./test/database`.
    - `TestOrder`, `TestOrderOfToday` and `TestNeeds` (`internal/database/migration`): each integration's chain runs right after the
      migration of core it needs, and a wrong `-- needs` fails.
    - `TestFold`: a database made by the migrations before the last fold (`test/database/testdata/before-fold.sql`),
      after `scripts/fold-prepare.sql` and `kam migration rebase`, has the same `pg_dump` schema, first rows and
      history as a fresh install, and every row it held. The rebase refuses a database that differs. Folding, the
      script and the test go at the v1 release.
11. Before a real database: make a backup, try the migration on a restored copy, compare its
    `pg_dump --schema-only` with a fresh install's, and compare the rows.

**An integration taken out of the build:** at start-up kam turns off its triggers on core's tables and drops its
foreign keys into them, keeping both in `schema_detached`, and leaves an admin notice. When it is in the build again they
are put back (the foreign keys `NOT VALID`) before its newer migrations run. `kam migration drop <kind>` removes it
for good: it writes its rows to a file, drops every name with its prefix and forgets its migrations.
