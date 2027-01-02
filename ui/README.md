# kam web app

React, TanStack Router and Query, Tailwind. After `pnpm install`, `pnpm generate` writes the API client, which git does
not keep (it needs Go and Java); run it again when a route changes. `pnpm dev` starts the app. `pnpm test` runs the component
tests (Vitest, next to what they test as `*.test.tsx`) and the checks in `tests/*.test.mjs`; `pnpm e2e` runs the browser
tests in `e2e/<area>` with Playwright against an kam from the Go harness (Git Bash and Docker).

| Script | What it does |
| --- | --- |
| `pnpm generate` | `docs/openapi.json` with Go (`kam openapi`), then the client in `packages/api/src/generated` with openapi-generator |
| `pnpm format` | oxfmt: 4 spaces, 100 columns, Tailwind classes in order (`.oxfmtrc.json`) |
| `pnpm lint` | oxlint, with the Tailwind class rules of `eslint-plugin-better-tailwindcss` as a JS plugin (`.oxlintrc.json`) |
| `pnpm check` | the format check and lint errors; `pnpm test` runs it first |
| `pnpm build` | type check, then the build into `internal/platform/web/dist`; `tests/bundle.test.mjs` then checks the first screen's size |

**Styles:** one Tailwind theme, `packages/components/src/styles.css`, with the tokens and the `@source` of the app.
`src/app/style.css` imports it and keeps the app's colour variables and the old class names that are still moving to
Tailwind. The generated `packages/api` is never formatted or linted.

| Folder | What belongs there |
| --- | --- |
| `src/app` | Start, addresses (`routes.tsx`), the frame with the menu (`Workspace.tsx`, `WorkspaceShell.tsx`), colours and the old base styles (`style.css`) |
| `src/features/<name>` | One part of kam with its pages, components, requests and styles: `account`, `board`, `inbox`, `integrations`, `items`, `onboarding`, `pilot`, `projects`, `reminders`, `search`, `settings`, `sign-in`, `wiki` |
| `src/features/<name>/components/<Screen>` | A screen of many parts: `index.tsx` and one file per part (the open item, the board) |
| `src/features/<name>/hooks` | The state of those screens, `use<Screen>*.ts` |
| `src/shared/components` | Components that several features use and that know about kam: people, links, logos, side menu |
| `src/shared/editor` | The text editor, Markdown, and the blocks for diagrams, drawings and formulas |
| `src/shared/files` | Attachments, previews and PDF pages |
| `src/shared/api` | The setup of the generated `@kam/api` client and the TanStack Query hooks per area (`hooks/`) |
| `src/shared/keyboard` | The registry of shortcuts (`shortcuts.ts`), the keys a person chose (`keyMap.ts`) and the one listener (`useShortcuts`) |
| `src/shared/lib` | Helpers without a screen: refusals, dates, rights, drafts |
| `src/shared/lively` | kam's lively mark in the app: the one coordinator of its reactions (one at a time, a cooldown, the person's switch) and the parts features place it with |
| `src/providers/<point>/<vendor>` | What differs between the vendors of a point (`codehost`, `auth`): name, mark, words, setup. `providers/registry.ts` collects them; pages ask it instead of naming a vendor |
| `packages/components` | Building blocks without any kam data, such as buttons and dialogs (`@kam/ui`) |

**Rules,** checked by `tests/structure.test.mjs`:

- No file directly in `src`, `src/features` or `src/shared`.
- At most 300 lines a file (`tests/size.test.mjs`); the older larger ones listed there may only shrink.
- `shared` never imports from `features` or `app`. `features` never imports from `app`.
- A provider imports only its own folder, the types of `providers/registry.ts` and `shared`.

A feature may use another feature. When three or more use the same thing, move it to `shared`.
