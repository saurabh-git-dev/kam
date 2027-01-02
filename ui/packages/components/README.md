# kam UI

Run `pnpm run storybook` from `ui` and open http://127.0.0.1:6006/. Run `pnpm run build:storybook` for a strict TypeScript check and static build. The Storybook toolbar switches between light and dark themes.

## Package

This private pnpm workspace package exposes source for Vite. Add `"@kam/ui": "workspace:*"` to a consumer when migrating it. Load `@kam/ui/styles.css` once at the Tailwind entry point and declare the consumer's own Tailwind source paths. The stylesheet includes Tailwind preflight and theme defaults. Avoid a second Tailwind import. Apply the dark class on the document root so overlays inherit it.

The shadcn CLI 4.24.1 generated the primitives in src/ui using `--base ui-sdk --preset b2BVEwLwm`. The Nova preset uses neutral, sky, emerald charts, Inter Variable, Lucide, subtle menus and small corners. Inter is served locally. src/shadcn.css is the matching shadcn Tailwind utility stylesheet, distributed under LICENSE.shadcn.md. Retain relative imports when refreshing generated code. Check keyboard behavior and overlays after upgrading the pinned beta SDK.

## Review

- Lab → Projects → Board and List share a sample dataset within each story. Switch layouts, edit labels in the detail sheet, move work from the ellipsis menu and toggle display properties.
- Lab → Projects → Labels and chips shows compact properties. Label names and colors are caller supplied. Use the same colors in every view. Preserve readable text and accessible names alongside icons.
- Lab → Wiki covers navigation, quick search and simple page notes. Rich editing is a separate implementation phase.
- Workspace contains mock integration, member, search and inbox examples. All stories use local fixtures with no service calls. Production callers must supply only authorized data from the kam query layer.

## Dialogs

Every dialog is `Dialog` and `DialogContent` with a `DialogHeader`, one `DialogBody` and a `DialogFooter` (or `AlertDialog`
for a confirm). The frame (`src/dialog.css`) does the rest: the body is the only part that scrolls, the dialog is never
taller than the part of the screen you can see (above an on-screen keyboard too), the header and footer get a divider
only while the body is scrolled, and below md it fills the screen with the safe areas inside. A confirm stays a centred
card. No dialog sets its own height, top or scroll; Storybook's Overlays → Dialog kinds shows each kind.

- `Dialog`: `dirty` asks "Discard changes?" in the footer when Esc or a press outside would drop them; `busy` keeps it
  open while it saves, its ✕ off with the reason in a tooltip.
- `DialogContent`:
  - `kind`: `form` (the default), `steps`, `sections`, `list`, `command` or `editor`, which sets the rest;
  - `size`: `sm` 440, `md` 560, `lg` 720, `xl` 880 or `full`;
  - `fixedHeight`: keeps the tallest height it has had, or starts from a length such as `"32rem"`;
  - `pinned`: keeps its top in place. A Stepper, tabs or growing past half the screen pin it too;
  - `fullScreenBelow`: `sm`, `md` (the default), `lg` or `false`.
- `DialogSections` in place of `DialogBody`: the sections on the left, only the chosen one scrolls; a row on a phone.
- The big editor (the expanded comment): `<DialogContent kind="editor">` with the mode's title in the header, the
  editor as the body (`className="p-0"` and let it fill), and the attachments and Send in the footer. It is 880 wide and
  44rem tall at most, fills the screen below md, and its footer stays above the on-screen keyboard.
- A sheet or side panel (`Sheet`) is not a dialog: the frame leaves it alone.
