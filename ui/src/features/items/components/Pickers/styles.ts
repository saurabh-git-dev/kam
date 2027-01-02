import { cn } from "@kam/ui"

export const option = cn(
    "flex w-full items-center gap-2 rounded-[5px] px-2 py-1.5 text-left text-[13px] wrap-anywhere hover:bg-accent focus-visible:bg-accent",
)

export const field = cn(
    "flex w-full min-w-0 items-center gap-2 rounded-[7px] border border-line bg-background px-2.5 py-1.75 text-left text-sm hover:border-(--link) aria-expanded:border-(--link) [&>svg:last-child]:ml-auto [&>svg:last-child]:flex-none [&>svg:last-child]:text-muted-foreground",
)

export const pickLook = cn(
    "relative inline-flex items-center justify-center gap-1.5 justify-self-start rounded-[7px] border border-line bg-card px-1.5 py-0.5 text-[13px] font-medium transition-colors hover:bg-muted aria-expanded:bg-muted aria-expanded:text-foreground",
)
export const multiLook = cn(
    "inline-flex min-h-6.5 max-w-full flex-wrap items-center gap-1.25 justify-self-start rounded-md px-1.25 py-0.75 text-[13px] text-muted-foreground enabled:hover:bg-muted enabled:hover:text-foreground aria-expanded:bg-muted aria-expanded:text-foreground [&>svg]:text-muted-foreground",
)
