// The looks of the open item's frame: the sheet, its body, the overview and the tabs' panels.

import { cn } from "@kam/ui"

/** The sheet at the right, wider on a large screen. The split view is wider still. */
export const sheet = (split: boolean) =>
    "gap-0 overflow-hidden bg-background text-[13px] shadow-[-8px_0_32px_#0002] data-[side=right]:max-w-none data-[side=right]:sm:max-w-none " +
    (split
        ? "data-[side=right]:w-[min(96vw,1040px)]"
        : "data-[side=right]:w-[min(100vw,560px)] min-[1280px]:data-[side=right]:w-170 min-[1600px]:data-[side=right]:w-190")

/** The tabs above, a panel in the middle and the composer below; in the split view the overview at the left. */
export const body = (split: boolean) =>
    "relative grid min-h-0 flex-1 border-t border-line " +
    (split
        ? "grid-cols-[1.1fr_1fr] grid-rows-[minmax(0,1fr)]"
        : "grid-cols-[minmax(0,1fr)] grid-rows-[auto_minmax(0,1fr)_auto]")

const scroll = cn("min-h-0 overflow-y-auto px-5 py-3.5 wrap-anywhere max-[721px]:p-3.5")

export const overview = (split: boolean) =>
    scroll + (split ? " row-1 border-r border-line" : " row-2")

/** The tabs and their panels: in the split view a column beside the overview. */
export const rail = (split: boolean) => (split ? "flex min-h-0 min-w-0 flex-col" : "contents")

export const feedLook = scroll + " row-2 flex-1"

/** The faces in an entry of the comments and the activity, smaller in a reply. */
export const entryLook = cn(
    "mb-5.5 flex items-start gap-3 [--face-ring:0_0_0_2px_var(--background)] [--face-text:10px] [--face:28px] [&_.kam-prose]:my-1.5 [&_time]:text-[11px] [&_time]:text-muted-foreground",
)

/** The replies below a comment, with a line at their left. */
export const repliesLook = cn(
    "mt-3 border-l-2 border-line pl-3.5 [&_li]:[--face-text:9px] [&_li]:[--face:22px] [&>form]:mt-3 [&>ol>li]:mb-3.5 [&>ol>li]:gap-2.5 [&>ol>li:last-child]:mb-0",
)

/** The names and values of the properties, a name in the first column. */
export const propertyGrid = cn(
    "grid auto-rows-[minmax(27px,auto)] grid-cols-[96px_minmax(0,1fr)] items-center gap-y-1 max-[721px]:grid-cols-[98px_minmax(0,1fr)] [&>span]:flex",
)

// A name is a muted icon and words. A date is a field without a border until it is pointed at. The type, cycle and
// module pickers have no box.
const typed = "[&_[data-look=pick]:is([name=type],[name=cycle],[name=module])]"
export const propertyParts =
    "[&>label.contents>span]:flex [&>label.contents>span]:items-center [&>label.contents>span]:gap-1.75 [&>label.contents>span]:text-muted-foreground [&>label.contents>span_svg]:size-3.75 [&>span]:items-center [&>span]:gap-1.75 [&>span]:text-muted-foreground [&>span_svg]:size-3.75 **:data-[look=pick]:max-w-full **:data-[look=pick]:min-w-0 [&_input[type=date]]:m-0 [&_input[type=date]]:w-34.5 [&_input[type=date]]:border-transparent [&_input[type=date]]:bg-transparent [&_input[type=date]]:px-1.25 [&_input[type=date]]:py-0.5 [&_input[type=date]:hover]:border-input " +
    `${typed}:border-transparent ${typed}:bg-transparent ${typed}:px-1 [&_[data-look=pick]:is([name=type],[name=cycle],[name=module]):hover]:bg-muted`

/** A button that unfolds more of a list: earlier replies, comments or activity. */
export const foldLook =
    "mb-3 inline-flex items-center gap-1 text-xs text-(--accent-text,var(--primary))"

/**
 * An entry off screen skips layout and paint until it comes near, as the board's cards do. Not while it holds a form
 * or the focus, whose menus would be clipped.
 */
export const farLook =
    "[contain-intrinsic-size:auto_120px] [&:not(:has(form,:focus-within))]:[content-visibility:auto]"
