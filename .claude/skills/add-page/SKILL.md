---
name: add-page
description: How to build or change a page of the kam web app so that it looks and works like the others. Use before touching ui/src or ui/packages.
---

# Build a page

**Look:** every page follows the styling rules in [add-component/styling.md](../add-component/styling.md), R1–R41.

**Place:** `ui/README.md` says which folder. One feature, one folder. `node --test tests/*.test.mjs` in `ui/` fails when a
file is in the wrong place.

**Size:** a file holds at most 300 lines (`tests/size.test.mjs`); the older larger files listed there may only shrink.
A screen that grows past that becomes a folder, as the open item did: `features/<name>/components/<Screen>/index.tsx`
for the shell and one file per part, its state in `features/<name>/hooks/use<Screen>*.ts`, and a small context when
many parts read the same things. How to cut one up is in [add-component](../add-component/SKILL.md).

**Look**

- Use the components of `@kam/ui` (Button, Dialog, Empty, Field, Select, Skeleton and so on) before making your own.
- Style with Tailwind classes next to the code. Write no new CSS file and no new class name. CSS stays only for text that
  a library draws: the editor, wiki text, PDF pages, and the colour variables in `src/app/style.css`.
- The theme is one file, `packages/components/src/styles.css` (`@import "tailwindcss"`, `@theme`, `@source`). A new
  token or a reusable style goes there as `@theme` or `@utility`, not as a class in a CSS file.
- Use colours by their name (`bg-panel`, `bg-canvas`, `bg-soft`, `border-line`, `text-muted`, `text-accent`), never as a
  fixed value, so light and dark both work.
- A settings page (workspace, project, personal or an integration) is laid out in this order: **what is true now** first
  (`Summary` with its facts, or a `StatusIcon` line), then **setting up as numbered steps** (`Steps`, or `Step` when a
  step holds a form) while something is not set up, then the lists, and **what is rarely needed folded away** in
  `Advanced` (or `More` inside a form), closed by default. Give `keepMounted` when a form reads folded fields. All of
  it is the one kit in `features/settings/components/Kit/`, re-exported by `features/settings/SettingsParts.tsx` with
  `Section`, `Listed`, `Popup`, `List`, `Row` and `IconAction`; don't make another. The side menu is
  `shared/components/SideMenu.tsx`.
- Short things (a state, a kind, an action in a row) are an icon with a `Tooltip` and an `aria-label` (`IconAction`,
  `StatusIcon`). A dialog has a minimum and maximum width and scrolls inside when tall; check it at 390 px.
- Ask before something is archived or removed with `confirm` from `shared/lib/confirm.ts`, never `window.confirm`.

**Work**

- A change that saves and shows the result is `useAction(mutationOptions, queryKeysToReadAgain)` from
  `shared/api/useAction.ts`, not a new `useMutation` with its own invalidation.
- An error is `<ErrorText error={x.error} />` (`shared/components/ErrorText.tsx`); a copy button is `CopyText` or
  `CopyLink` (`shared/components/CopyLink.tsx`).
- Requests go through the TanStack Query hooks in `shared/api/hooks/<area>.ts`, built on the generated `@kam/api`
  client. A refusal arrives as `Refused` (`shared/lib/request.ts`) with kam's words and its field errors. Never call
  `fetch` from a component, and never edit `@kam/api` by hand: `pnpm generate` writes it.
- Hide what someone may not use (`can` in `shared/lib/me.ts`). The server checks it again.
- Show something for loading, empty and error. Say what the person can do next.
- Opening a page never calls a model.
- **The first screen stays small** (under 600 kB of script, `tests/bundle.test.mjs`). A page, a dialog or a notice that
  is not on every screen loads with `lazy` (`app/pages.ts` for the workspace's pages). Import query keys, not the hook
  file of another area, where only the key is needed; a hook file creates its API client when it loads.

**Words:** short, plain English. Buttons say what happens ("Add repository"), and deleting says what is lost.

**Format and lint:** files are indented with 4 spaces, 100 columns, and oxfmt puts Tailwind classes in order. Run
`pnpm format` before committing. `pnpm test` starts with `pnpm check` (format check and lint errors); `pnpm lint` also
lists the warnings, which are old class names and accessibility findings to clear as screens are touched. Keep a name
that is unused on purpose by starting it with `_`; don't turn a rule off for a file.

**Before it is done:** a UI change does not need a full test. A minor check of its logic is enough: `npm run build` in
`ui/` (it type-checks) and the tests beside the code you changed. Only for a new page, or a change that is significantly
bigger or changes several things at once, also open it in light and dark and at 390 px width, use it with the keyboard
only, and check that a person with fewer rights sees the right thing.
