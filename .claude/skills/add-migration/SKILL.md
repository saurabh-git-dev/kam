---
name: add-migration
description: How to change the database of kam safely. Use before adding a table, column, function or trigger, or touching anything in internal/core/migrations, an integration's migrations or internal/database/migration.
---

# Change the database

Every change to the database is a migration, and every migration has an owner:

- **Core:** `internal/core/migrations/NNNN_<area>_<what>.sql`, one numbering for all of core. The area comes first
  (accounts, apps, projects, items, wiki, notifications, pilot, codehosts, webhooks, imports, backups, health), so
  `docs/schema/<area>.md` knows where a table belongs. Tables, functions and triggers are all migrations.
  0001–0012 make each area's tables and 0013–0020 its functions and triggers, in their form at the fold (ATL-294). A
  table that sits in another area's file, because a foreign key needs a table made there, says its own area on the
  line before it (`-- area: projects`). A new table later is a new migration, as usual.
- **An integration:** `internal/integrations/<kind>/migrations/NNNN_<kind>_<what>.sql`, numbered per integration.
  Every name it makes (table, index, view, function, trigger, constraint, type) starts with `<kind>_`, such as
  `slack_`, and it writes only its own tables and those in `rules.Shared` (rows that core reads from every
  integration, such as `notification_accounts` and `code_host_sites`). Its queries in `queries/` use only its tables.
  Each of its migrations says, before `-- migrate: up`, which migration of core it runs after, by its full name:
  `-- needs: core/0020_webhooks_functions`. Write the newest of core's when you write it.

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
6. **What integrations may do to core:** only foreign keys from their own tables into core's, and triggers on core's
   tables, each named with their prefix. They never change a table of core's, and never write core's rows in a
   migration (their triggers keep the rows of `rules.Shared`).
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
      `KAM_UPDATE_SCHEMA_DOCS=1 bash scripts/test-db.sh -run TestMigrations ./internal/integration`.
    - `TestOrder`, `TestOrderOfToday` and `TestNeeds` (`internal/database/migration`): each integration's chain runs right after the
      migration of core it needs, and a wrong `-- needs` fails.
    - `TestRebase`: a database made by earlier migrations and one made fresh must be the same; `kam migration rebase`
      refuses to move one that is not.
11. Before a real database: make a backup, try the migration on a restored copy, compare its
    `pg_dump --schema-only` with a fresh install's, and compare the rows.

**Folding the history again** (as ATL-294 did): keep the groups (each area's tables, then its functions; each
integration's tables, then its triggers) and write each object in its final form, without later ALTERs, from a fresh
database the old files built. Check that the two databases dump the same, and move existing databases with
`kam migration rebase`, which writes the new rows into `schema_history` and refuses unless the database is what the new
files make.

**An integration taken out of the build:** at start-up kam turns off its triggers on core's tables and drops its
foreign keys into them, keeping both in `schema_detached`, and leaves an admin notice. When it is in the build again they
are put back (the foreign keys `NOT VALID`) before its newer migrations run. `kam migration drop <kind>` removes it
for good: it writes its rows to a file, drops every name with its prefix and forgets its migrations.
