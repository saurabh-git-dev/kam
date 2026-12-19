---
name: review-clutter
description: A checklist to run over a Go or UI change before committing it, for the clutter that makes kam's code hard to read. Use before committing changes under internal/ or ui/src.
---

# Review clutter

Read the diff once with this list. Fix what it finds in the same change. Leave unrelated code alone, as AGENTS.md says.

**Size**
- A function over 100 lines, or a file over 300 (the UI's `tests/size.test.mjs` enforces 300): cut it into parts
  ([add-component](../add-component/SKILL.md) for the UI).
- A component with more than 5 `useState`: move the state into a hook.

**Reading**
- A nested ternary: use an early return or a small function.
- A comment in the middle of an expression, or one that says *what* the next line does: say *why*, or remove it.
- A name over 24 letters, or an alias that only renames something: use the original name.
- A helper used once, in a different file: put it next to its one use.

**Types and errors**
- `?? ""`, `?.` or a default on a value that can't be missing: trust the type.
- `as unknown as`: fix the type instead.
- A swallowed error (`catch {}`, `.catch(() => {})`, `_ = err`): handle it, show it with `ErrorText`, or write why it
  can be dropped.

**Data**
- A direct `xApi` call or a literal query key in a component: go through the hooks in `shared/api/hooks`, and through
  `useAction` for changes.
- A query that reads without the caller's rights: every read goes through the query layer (AGENTS.md).

**Providers**
- A `switch` or `if` on a provider kind outside its own folder: ask the registry of its extension point
  ([add-provider](../add-provider/SKILL.md)).
- A provider importing the database, a service, another provider or another point: hand it what it needs through its
  Plug.
