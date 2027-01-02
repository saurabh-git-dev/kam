import { cn } from "@kam/ui"

export const option = cn(
    "flex w-full items-center gap-2 rounded-[5px] px-2 py-1.5 text-left text-[13px] wrap-anywhere hover:bg-hover focus-visible:bg-hover",
)

export const field = cn(
    "flex w-full min-w-0 items-center gap-2 rounded-[7px] border border-line bg-bg px-2.5 py-1.75 text-left text-sm hover:border-primary aria-expanded:border-primary [&>svg:last-child]:ml-auto [&>svg:last-child]:flex-none [&>svg:last-child]:text-ink-faint",
)

export const pickLook = cn(
    "relative inline-flex items-center justify-center gap-1.5 justify-self-start rounded-[7px] border border-line bg-panel px-1.5 py-0.5 text-[13px] font-medium transition-colors hover:bg-hover aria-expanded:bg-hover aria-expanded:text-ink",
)
export const multiLook = cn(
    "inline-flex min-h-6.5 max-w-full flex-wrap items-center gap-1.25 justify-self-start rounded-md px-1.25 py-0.75 text-[13px] text-ink-faint enabled:hover:bg-hover enabled:hover:text-ink aria-expanded:bg-hover aria-expanded:text-ink [&>svg]:text-ink-faint",
)
