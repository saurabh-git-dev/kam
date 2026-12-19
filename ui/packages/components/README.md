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
