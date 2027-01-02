import { cn } from "@kam/ui"

export const form = cn(
    "grid gap-4 **:data-[slot=native-select-wrapper]:w-full [&_:is(label,legend)]:text-sm [&_:is(label,legend)]:font-medium [&_:is(label,legend)]:text-ink-soft [&_label+[data-slot=pick-field]]:mt-1.5 [&_small]:mt-1 [&_small]:block [&_small]:text-xs [&_small]:font-normal [&_small]:text-ink-faint",
)

export const row = cn(
    "flex min-h-row items-center gap-3 py-1 pr-3 pl-4.5 not-first:border-t not-first:border-line hover:bg-hover/45 max-[480px]:gap-2 max-[480px]:pl-3",
)

export const note = cn("text-xs font-normal text-ink-faint")
