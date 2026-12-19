// The looks the project settings pages share.

import { cn } from "@kam/ui"

/** A list of rows in a card. */
export const listBox = cn(
    "divide-y divide-line overflow-hidden rounded-xl border border-line bg-panel",
)

/** What a list says when it has nothing. */
export const emptyBox = cn(
    "rounded-xl border border-dashed border-line px-4 py-10 text-center text-muted",
)
