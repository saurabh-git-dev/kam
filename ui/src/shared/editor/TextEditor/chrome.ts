// The looks of the editor's own tools. `kam-editor`, `format-bar` and `block-options` stay as names because the
// comment box's rules in app/style.css find the editor by them.

import { cn } from "@kam/ui"

export const box = cn(
    "kam-editor flex min-w-0 flex-col overflow-hidden rounded-[10px] border border-input bg-canvas focus-within:border-[color-mix(in_srgb,var(--primary)_65%,var(--input))]",
)
/** Text edited where it stands. A strip on its left keeps the pointer on the text while it crosses to a block's handle. */
export const inlineBox = cn(
    "kam-editor inline-editor relative min-w-0 before:absolute before:inset-y-0 before:right-full before:-left-6",
)

export const toolbar = cn(
    "format-bar flex flex-wrap items-center gap-0.5 border-b border-line px-1.75 py-1.25 text-xs/normal text-muted-foreground max-[480px]:in-[.composer]:px-1",
)
export const floatingToolbar = cn(
    "format-bar flex flex-wrap items-center gap-0.5 px-1.75 py-1.25 text-xs/normal text-muted-foreground",
)
export const topBar = cn(
    "flex flex-wrap items-center gap-0.5 border-b border-line bg-sidebar px-1.75 py-1.25 text-xs/normal text-muted-foreground",
)
export const floatingTopBar = cn(
    "flex flex-wrap items-center gap-0.5 px-1.75 py-1.25 text-xs/normal text-muted-foreground",
)
export const blockOptions = cn(
    "block-options flex flex-wrap items-center gap-0.5 border-b border-line bg-panel px-1.75 py-1.25 text-xs/normal text-foreground",
)

export const iconButton = cn(
    "inline-flex items-center gap-1.5 rounded-[5px] p-1.25 font-medium hover:bg-primary/12 hover:text-(--link) aria-pressed:bg-primary/12 aria-pressed:text-(--link) [&_svg]:size-3.5",
)
export const textButton = cn(
    "inline-flex items-center gap-1.5 rounded-[5px] px-1.75 py-1 font-medium hover:bg-primary/12 hover:text-(--link) aria-pressed:bg-primary/12 aria-pressed:text-(--link)",
)
export const menuItem = cn(
    "flex w-full items-center gap-2 rounded-[5px] px-2 py-1.5 text-left text-[13px] not-last:mb-0.5 hover:bg-primary/16 focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-primary disabled:opacity-45",
)
