/** A picker of the new item form: a bordered button with what is chosen. */

import { cn } from "@kam/ui"

export const look = cn(
    "inline-flex min-h-7.5 max-w-full flex-wrap items-center justify-start gap-1.5 rounded-[7px] border border-line bg-panel px-2.25 py-1 text-[13px] font-medium text-foreground hover:bg-soft disabled:opacity-60 aria-expanded:bg-soft",
)

export const toggled = (list: string[], id: string) =>
    list.includes(id) ? list.filter((one) => one !== id) : [...list, id]
