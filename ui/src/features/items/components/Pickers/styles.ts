// The looks of the pickers' menus and dialogs.

import { cn } from "@kam/ui"

export const menu = cn(
    "z-60 max-h-[min(360px,65dvh,var(--available-height,65dvh))] w-[min(246px,calc(100vw-24px))] gap-0.75 overflow-y-auto p-1.25 shadow-[0_8px_26px_#0002,0_0_0_1px_var(--border)]",
)
/** The menu of a picker that is a form field: as wide as the field. */
export const fieldMenu = cn(
    "z-60 max-h-[min(360px,65dvh,var(--available-height,65dvh))] w-[min(var(--anchor-width,360px),calc(100vw-24px))] gap-0.75 overflow-y-auto p-1.25 shadow-[0_8px_26px_#0002,0_0_0_1px_var(--border)] [&_[data-option]>svg]:flex-none",
)

export const option = cn(
    "flex w-full items-center gap-2 rounded-[5px] px-2 py-1.5 text-left text-[13px] wrap-anywhere hover:bg-accent focus-visible:bg-accent",
)

export const search = cn(
    "flex items-center gap-1.5 border-b border-line px-1.75 pt-0.5 pb-1.25 text-muted focus-within:border-primary [&_input]:m-0 [&_input]:min-w-0 [&_input]:border-none [&_input]:bg-transparent [&_input]:px-0 [&_input]:py-1.25 [&_input]:outline-none",
)

export const caption = cn("block px-2 py-1.25 text-xs text-muted")

/** A picker that is a form field, with its label above. */
export const field = cn(
    "flex w-full min-w-0 items-center gap-2 rounded-[7px] border border-line bg-background px-2.5 py-1.75 text-left text-sm hover:border-(--link) aria-expanded:border-(--link) [&>svg:last-child]:ml-auto [&>svg:last-child]:flex-none [&>svg:last-child]:text-muted-foreground",
)

/** A picker in the open item: a small box, or for several values the faces or labels themselves. */
export const pickLook = cn(
    "relative inline-flex items-center justify-center gap-1.5 justify-self-start rounded-[7px] border border-line bg-card px-1.5 py-0.5 text-[13px] font-medium transition-colors hover:bg-muted aria-expanded:bg-muted aria-expanded:text-foreground",
)
export const multiLook = cn(
    "inline-flex min-h-6.5 max-w-full flex-wrap items-center gap-1.25 justify-self-start rounded-md px-1.25 py-0.75 text-[13px] text-muted-foreground enabled:hover:bg-muted enabled:hover:text-foreground aria-expanded:bg-muted aria-expanded:text-foreground [&>svg]:text-muted-foreground",
)

/** A list of items in a dialog to pick from. */
export const list = cn("max-h-[45dvh] overflow-auto")
