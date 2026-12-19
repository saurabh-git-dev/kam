// The looks of the editor's own tools. `kam-editor`, `format-bar` and `block-options` stay as names because the
// comment box's rules in app/style.css find the editor by them.

import { cn } from "@kam/ui"

/** The box around the text. */
export const box = cn(
    "kam-editor flex min-w-0 flex-col overflow-hidden rounded-[10px] border border-input bg-canvas focus-within:border-[color-mix(in_srgb,var(--primary)_65%,var(--input))]",
)
/** Text edited where it stands. A strip on its left keeps the pointer on the text while it crosses to a block's handle. */
export const inlineBox = cn(
    "kam-editor inline-editor relative min-w-0 before:absolute before:inset-y-0 before:right-full before:-left-6",
)

/** The toolbar above the text. In a narrow comment box it gives its buttons more room. */
export const toolbar = cn(
    "format-bar flex flex-wrap items-center gap-0.5 border-b border-line px-1.75 py-1.25 text-xs/normal text-muted-foreground max-[480px]:in-[.composer]:px-1",
)
/** The tools beside selected text. */
export const floatingToolbar = cn(
    "format-bar flex flex-wrap items-center gap-0.5 px-1.75 py-1.25 text-xs/normal text-muted-foreground",
)
/** A bar of words above the text: Markdown, or a table's rows and columns. */
export const topBar = cn(
    "flex flex-wrap items-center gap-0.5 border-b border-line bg-sidebar px-1.75 py-1.25 text-xs/normal text-muted-foreground",
)
/** A table's rows and columns beside selected text. */
export const floatingTopBar = cn(
    "flex flex-wrap items-center gap-0.5 px-1.75 py-1.25 text-xs/normal text-muted-foreground",
)
/** The blocks to insert, below the toolbar. */
export const blockOptions = cn(
    "block-options flex flex-wrap items-center gap-0.5 border-b border-line bg-panel px-1.75 py-1.25 text-xs/normal text-foreground",
)

/** A button with an icon in a toolbar. Pressed shows a mark that is on. */
export const iconButton = cn(
    "inline-flex items-center gap-1.5 rounded-[5px] p-1.25 font-medium hover:bg-primary/12 hover:text-(--link) aria-pressed:bg-primary/12 aria-pressed:text-(--link) [&_svg]:size-3.5",
)
/** A button with words in a bar. */
export const textButton = cn(
    "inline-flex items-center gap-1.5 rounded-[5px] px-1.75 py-1 font-medium hover:bg-primary/12 hover:text-(--link) aria-pressed:bg-primary/12 aria-pressed:text-(--link)",
)
/** The last button of the toolbar, at its right end. */
export const iconButtonEnd = cn(
    "ml-auto inline-flex items-center gap-1.5 rounded-[5px] p-1.25 font-medium hover:bg-primary/12 hover:text-(--link) aria-pressed:bg-primary/12 aria-pressed:text-(--link) [&_svg]:size-3.5",
)

/** A choice in the menu of a block. It can be reached with the arrow keys. */
export const menuItem = cn(
    "flex w-full items-center gap-2 rounded-[5px] px-2 py-1.5 text-left text-[13px] hover:bg-primary/16 focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-primary disabled:opacity-45",
)
