import { cn } from "@kam/ui"

export const sheet =
    "gap-0 overflow-hidden bg-background text-sm shadow-float data-[side=right]:w-[min(100vw,calc(var(--spacing)*265))] data-[side=right]:max-w-none data-[side=right]:sm:max-w-none"

/** Two columns, each with its own scroll. On a narrow screen the side comes first, with a scroll of its own too. */
export const body =
    "relative grid min-h-0 flex-1 grid-cols-[minmax(0,1fr)_calc(var(--spacing)*80)] grid-rows-[minmax(0,1fr)] border-t border-line max-lg:grid-cols-[minmax(0,1fr)] max-lg:grid-rows-[auto_minmax(0,1fr)]"

/** The title, the feed's scroll, the notices and the composer. */
export const mainColumn =
    "flex min-h-0 min-w-0 flex-col border-r border-line max-lg:row-2 max-lg:border-r-0"

export const sideColumn =
    "min-h-0 min-w-0 overflow-y-auto wrap-anywhere max-lg:row-1 max-lg:max-h-[40dvh] max-lg:border-b max-lg:border-line"

export const feedLook = "min-h-0 flex-1 overflow-y-auto px-5 py-3.5 wrap-anywhere max-md:p-3.5"

export const entryLook = cn(
    "mb-5.5 flex items-start gap-3 [--face-ring:0_0_0_2px_var(--background)] [--face-text:10px] [--face:28px] [&_.kam-prose]:my-1.5 [&_time]:text-[11px] [&_time]:text-muted-foreground",
)

export const repliesLook = cn(
    "mt-3 border-l-2 border-line pl-3.5 [&_li]:[--face-text:9px] [&_li]:[--face:22px] [&>form]:mt-3 [&>ol>li]:mb-3.5 [&>ol>li]:gap-2.5 [&>ol>li:last-child]:mb-0",
)

export const propertyGrid = cn(
    "grid auto-rows-[minmax(27px,auto)] grid-cols-[96px_minmax(0,1fr)] items-center gap-y-1 max-[721px]:grid-cols-[98px_minmax(0,1fr)] [&>span]:flex",
)

// The type, cycle and module pickers have no box.
const typed = "[&_[data-look=pick]:is([name=type],[name=cycle],[name=module])]"
export const propertyParts =
    "[&>label.contents>span]:flex [&>label.contents>span]:items-center [&>label.contents>span]:gap-1.75 [&>label.contents>span]:text-muted-foreground [&>label.contents>span_svg]:size-3.75 [&>span]:items-center [&>span]:gap-1.75 [&>span]:text-muted-foreground [&>span_svg]:size-3.75 **:data-[look=pick]:max-w-full **:data-[look=pick]:min-w-0 [&_input[type=date]]:m-0 [&_input[type=date]]:w-34.5 [&_input[type=date]]:border-transparent [&_input[type=date]]:bg-transparent [&_input[type=date]]:px-1.25 [&_input[type=date]]:py-0.5 [&_input[type=date]:hover]:border-input " +
    `${typed}:border-transparent ${typed}:bg-transparent ${typed}:px-1 [&_[data-look=pick]:is([name=type],[name=cycle],[name=module]):hover]:bg-muted`

export const foldLook =
    "mb-3 inline-flex items-center gap-1 text-xs text-(--accent-text,var(--primary))"

/**
 * An entry off screen skips layout and paint until it comes near, as the board's cards do. Not while it holds a form
 * or the focus, whose menus would be clipped.
 */
export const farLook =
    "[contain-intrinsic-size:auto_120px] [&:not(:has(form,:focus-within))]:[content-visibility:auto]"
