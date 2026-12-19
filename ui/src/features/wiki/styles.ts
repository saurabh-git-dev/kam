// The looks the wiki's reading and writing share.

import { cn } from "@kam/ui"

/**
 * The title of a page, as a heading or as the field it is written in. Its size is important: on a phone the fields
 * of app/style.css grow to 16px, and that rule is outside the layers.
 */
const titleBase = cn(
    "m-0 min-w-0 resize-none overflow-hidden border-0 bg-transparent p-0 text-3xl! leading-[1.2] font-semibold tracking-tight wrap-anywhere outline-none",
)

/** The title over a page. */
export const title = titleBase + " mb-2"

/** The title field: a block with room under it. */
export const titleField = titleBase + " mb-4 block w-full"

/** The text of a page. */
export const content = cn("text-sm/[1.8] wrap-anywhere")

/**
 * A bar over the text about a draft, with its buttons. As tall as the line it replaces, so text stays put when
 * someone clicks into it.
 */
export const draftBar = cn(
    "sticky top-2 z-5 -mt-3 mb-2.5 flex min-h-10.5 flex-wrap items-center gap-2 rounded-[10px] border border-line bg-panel py-1 pr-1.5 pl-3 [&>small]:flex-1 [&>small]:text-muted-foreground",
)
