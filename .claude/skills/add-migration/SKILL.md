---
name: add-migration
description: How to change the database of kam safely. Use before adding a table, column, function or trigger, or touching anything in internal/core/migrations, an integration's migrations or internal/database/migration.
---

# Change the database

Every change to the database is a migration, and every migration has an owner:

- **Core:** `internal/core/migrations/NNNN_<area>_<what>.sql`, one numbering for all of core. The area comes first
  (accounts, apps, projects, items, wiki, notifications, pilot, codehosts, webhooks, imports, backups, health), so
  `docs/schema/<area>.md` knows where a table belongs. Tables, functions and triggers are all migrations.
- **An integration:** `internal/integrations/<kind>/migrations/NNNN_<kind>_<what>.sql`, numbered per integration.
  Every name it makes (table, index, view, function, trigger, constraint, type) starts with `<kind>_`, such as
  `slack_`, and it writes only its own tables and those in `rules.Shared` (rows that core reads from every
  integration, such as `notification_accounts` and `code_host_sites`). Its queries in `queries/` use only its tables.

`go generate ./internal/database/migrations` checks them and copies them into the gitignored
`internal/database/migrations` folder with a manifest: core first, then each integration in the order of
`internal/integrations/all`. kam runs only that folder, records each migration in `schema_history` with its way down,
and refuses a file that changed after it ran. At start-up it checks again that an integration made only names with its
prefix.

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
6. **Core never uses `CASCADE` on a table an integration points at**, and never drops or renames such a column without
   a migration of that integration first: an integration taken out of the build keeps its tables, apart from core's,
   and must find core's as it left them when it comes back.
7. Run `go generate ./...`: it combines the migrations, then sqlc writes each area's `internal/core/<area>/queries/*.gen.go`
   and each integration's `queries/*.gen.go` from the queries beside them. The generated files are gitignored. sqlc is
   pinned in `go.mod` (`go tool sqlc`) and needs cgo; on Windows with MinGW the step adds `CGO_LDFLAGS=-lssp`.
8. Run `bash scripts/test-db.sh`. `TestMigrations` runs every migration up, all of them down, and up again; write
   `docs/schema` again with `KAM_UPDATE_SCHEMA_DOCS=1 bash scripts/test-db.sh -run TestMigrations ./internal/integration`.
9. Before a real database: make a backup, try the migration on a restored copy, and compare the rows.

**An integration taken out of the build:** at start-up kam turns off its triggers on core's tables and drops its
foreign keys into them, keeping both in `schema_detached`, and leaves an admin notice. When it is in the build again they
are put back (the foreign keys `NOT VALID`) before its newer migrations run. `kam migration drop <kind>` removes it
for good: it writes its rows to a file, drops every name with its prefix and forgets its migrations.
