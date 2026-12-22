---
name: propose-schema
description: The gate before kam gets a new table, database function or trigger. Use as soon as a task looks likely to need one, before writing a migration, a query or any code that relies on it. It says how to check that the task really needs it, and how to put the plan and the schema to the person for a yes.
---

# Propose a table or function before adding it

A new table, database function or trigger is never added on the agent's own decision. Each one stays for good: it
is migrated, backed up, documented, covered by the permissions and carried by every integration that reads it. So the
agent first tries to do without, and when the feature really needs it, proposes it and waits for the person to say yes.

**What needs the gate:** `CREATE TABLE`, a new `CREATE FUNCTION` and a new trigger, in core or in an integration.

**What does not:** a column or an index on a table that exists, and writing an existing function again with
`CREATE OR REPLACE` to fix it. Those go straight to [add-migration](../add-migration/SKILL.md).

## 1. Try to do without

Read `docs/schema/<area>.md` of the area, and of the areas beside it, before deciding. Then answer each of these:

- **Does a table already hold this?** A row of the same thing with one more column is a column, not a table.
- **Is it a setting?** What an admin or a person chooses belongs with the settings that exist.
- **Is it kept at all?** Something that can be worked out from rows that exist when it is read needs no table.
- **Can it be Go or a query?** A rule that only kam's own code must follow belongs in the area's service. A function or
  trigger is right only when the rule must hold for every writer, integrations included, or when the work must happen
  in the same statement as the write.
- **Does another area already offer it?** Ask through its `service_shared.go` rather than keeping a second copy.

If one of these does the job, use it and say in your report which one. No proposal is needed.

## 2. Write the proposal

When the feature still needs it, write the proposal for the person. Keep it short enough to read in a few minutes:

- **Why:** what the feature must do that cannot be done today, and which of the ways above you tried and why each fell short.
- **Owner:** the area of core, or the integration, and the migration's file name.
- **The schema:** the `CREATE TABLE` text as it would be written: columns with types, what may be empty, defaults, keys,
  foreign keys with what happens on delete, and indexes with the query each one serves. For a function or trigger: its
  name, what it takes and returns, which tables it reads and writes, and what calls it.
- **Who may see the rows:** where the visibility comes from, and which column carries it for anything that comes from
  outside.
- **How it is read and written:** the queries, and which area's service offers them to others.
- **Growth:** about how many rows, what makes them grow, and what removes them.
- **The way down:** what going back does to rows that exist.
- **What else changes:** routes, jobs, the web app and integrations that would rely on it.
- **What you would leave out:** columns and tables you thought of and dropped, so the person can put one back.

## 3. Ask, and wait

Put the proposal where the task came from: in the conversation, or as a comment on the work item when the task came
from one. Ask plainly whether to build it as proposed.

- **Until the yes:** write no migration, no query and no code that relies on the new table or function. Parts of the
  task that do not rely on it may go on.
- **Only a plain yes counts,** from the person and about this proposal. An answer to another question, an earlier
  go-ahead for the task, or silence does not.
- **A change asked for** means a changed proposal and a new yes, unless the person wrote the change out themself.

## 4. Build what was agreed

Follow [add-migration](../add-migration/SKILL.md). If the schema has to differ from what was agreed, in a table, a column's
meaning, a key or who may see the rows, stop and ask again with what changed and why. Say in your report which proposal
the migration follows.
