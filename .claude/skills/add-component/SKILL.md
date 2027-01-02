---
name: add-component
description: How to add a component to the kam web app or cut a large screen into parts. Use before adding a .tsx file under ui/src or ui/packages/components, or when a file nears 300 lines.
---

# Add a component

**The look follows [styling.md](styling.md)**, rules R1–R41: only tokens, only the shared components, the same size for the same thing everywhere. Name a rule in a review by its number.

**Which place**

- A building block without kam data (a button, a dialog, a chip): `ui/packages/components` (`@kam/ui`), with a story.
- A component of one feature: next to it in `features/<name>/`. A screen of many parts: `features/<name>/components/<Screen>/`.
- Used by three or more features and it knows kam: `shared/components`.

**Small parts.** One part does one thing and reads as a whole on one screen; 300 lines is the hard limit
(`tests/size.test.mjs`). The screens that were split already are the pattern to follow:

- `features/items/components/ItemPanel/`: `index.tsx` is the shell (sheet, header, the two columns); Header, Title, Feed, Side, Properties, Comments,
  Relations, Resources … are parts; `context.ts` holds what every part reads (the item's address, its details, rights,
  the write); the state is in `features/items/hooks/useItemPanel*.ts`.
- `features/board/components/ProjectBoard/` with `features/board/hooks/useBoard*.ts`.
- `shared/editor/TextEditor/`: parts and `useTextEditor*.ts` in one folder.

**How to cut one up**

1. Move the state first: queries, mutations, effects and derived values go into hooks. The component then only lays out.
2. Then the parts, one section per commit, each green, each with a Vitest test next to it (`*.test.tsx`) that checks what
   the part does, not a snapshot.
3. Give parts what they need through props, or a small context when most of them read the same thing. No prop lists of
   twenty, and no part that reaches for data its parent already has.
4. Same roles, labels, text and keyboard behaviour as before: the Playwright area of the screen and light, dark and
   390 px screenshots say so.
5. The screen's CSS goes to Tailwind classes beside the code as it moves; delete the CSS file when it is empty.

**Avoid:** nested ternaries for a status line, prose asides inside logic, aliases that only rename, `?.` and `?? ""` on
values that can't be missing, one-use helpers, `as unknown as`. Swallowing an error (`.catch(() => {})`) needs a reason
in a comment.
