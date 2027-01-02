// The looks of the editor's own tools. `kam-editor` and `format-bar` stay as names because the comment box's rules in
// app/style.css find the editor by them.

import { cn } from "@kam/ui"

export const box = cn(
    "kam-editor flex min-w-0 flex-col overflow-hidden rounded-lg border border-line bg-panel transition-colors duration-120 focus-within:border-line-strong",
)
/** Text edited where it stands. A strip on its left keeps the pointer on the text while it crosses to a block's handle. */
export const inlineBox = cn(
    "kam-editor inline-editor relative min-w-0 before:absolute before:inset-y-0 before:right-full before:-left-6",
)

export const floatingToolbar = cn(
    "format-bar flex flex-wrap items-center gap-0.5 px-1.5 py-1 text-xs/normal text-ink-faint",
)
export const topBar = cn(
    "flex flex-wrap items-center gap-0.5 border-b border-line bg-sub px-1.5 py-1 text-xs/normal text-ink-faint",
)
export const floatingTopBar = cn(
    "flex flex-wrap items-center gap-0.5 px-1.5 py-1 text-xs/normal text-ink-faint",
)

// On a touch screen the tools are as tall as the large control. They keep their width, so a phone's bar fits one row.
export const iconButton = cn(
    "inline-flex size-7 items-center justify-center gap-1.5 rounded-md font-medium text-ink-faint focus-ring transition-colors duration-120 hover:bg-hover hover:text-ink aria-pressed:bg-primary-soft aria-pressed:text-primary-text pointer-coarse:h-ctl-lg [&_svg]:size-4",
)
export const textButton = cn(
    "inline-flex h-7 items-center gap-1.5 rounded-md px-2 font-medium text-ink-faint focus-ring transition-colors duration-120 hover:bg-hover hover:text-ink aria-pressed:bg-primary-soft aria-pressed:text-primary-text pointer-coarse:h-ctl-lg",
)
export const menuItem = cn(
    "flex h-row w-full items-center gap-2 rounded-md px-2 text-left text-sm text-ink not-last:mb-0.5 hover:bg-hover focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-primary disabled:opacity-45",
)
