// The looks the parts of a project's workflow settings share: their lists and their dialogs.

import { cn } from "@kam/ui"

/** A dialog with a form: never wider than the screen, and it scrolls inside when it is tall. */
export const dialog = cn("max-h-[90dvh] overflow-y-auto sm:max-w-md")

/** The form in such a dialog: its fields one under the other, each with a small note below. */
export const form = cn(
    "mt-1.5 grid gap-4.5 **:data-[slot=native-select-wrapper]:w-full [&_:is(label,legend)]:text-[13px] [&_:is(label,legend)]:font-medium [&_small]:mt-1.5 [&_small]:block [&_small]:text-xs [&_small]:font-normal [&_small]:text-muted-foreground",
)

export const buttons = cn("flex justify-end gap-2")

/** A row of a list of statuses, labels or fields. */
export const row = cn(
    "flex items-center gap-3 py-2.5 pr-3 pl-4.5 not-first:border-t not-first:border-line hover:bg-soft/45 max-[480px]:gap-2 max-[480px]:pl-3",
)

export const note = cn("text-xs font-normal text-muted")
