import { cn } from "@kam/ui"

export const sheet =
    "gap-0 overflow-hidden bg-panel outline-none text-sm shadow-float data-[side=right]:w-[min(100vw,calc(var(--spacing)*265))] data-[side=right]:max-w-none data-[side=right]:sm:max-w-none"

/**
 * Two columns, each with its own scroll. On a tablet the side comes first, with a scroll of its own too. On a phone
 * there is one column, whose feed holds the side at its end.
 */
export const body =
    "relative grid min-h-0 flex-1 grid-cols-[minmax(0,1fr)_calc(var(--spacing)*80)] grid-rows-[minmax(0,1fr)] border-t border-line max-lg:grid-cols-1 max-lg:grid-rows-[auto_minmax(0,1fr)] max-md:grid-rows-1"

/** The title, the feed's scroll, the notices and the composer. */
export const mainColumn =
    "flex min-h-0 min-w-0 flex-col border-r border-line max-lg:row-2 max-lg:border-r-0 max-md:row-1"

export const sideColumn =
    "slim-scrollbar min-h-0 min-w-0 overflow-y-auto wrap-anywhere max-lg:row-1 max-lg:max-h-[40dvh] max-lg:border-b max-lg:border-line"

export const feedLook =
    "slim-scrollbar min-h-0 flex-1 overflow-y-auto px-4 pt-2 pb-3 wrap-anywhere max-md:px-3"

/** A comment card after an event: 8px off it, where two cards stand 12px apart. */
export const afterEvent = "[[data-event]+&]:mt-1.5"

/** A comment, or what stands in for one: a card with its face in the header. */
export const entryLook = cn(
    "mb-3 flex items-start gap-2 [--face:--spacing(5.5)] [&_time]:text-ink-faint",
    afterEvent,
)

/**
 * The feed's timeline: a faint line down the left gutter, from the first entry to the last, clear of the comment cards
 * beside it; events hang on it by a dot. In Activity (`data-faded`) the events step back behind the comments.
 * The line takes no part in scroll anchoring: as tall as the feed, it would be the anchor, and older comments read in
 * above would push the reader's place away.
 */
export const timeline = cn(
    "relative pl-5.5 [--ink-fade:color-mix(in_oklab,var(--k-ink-faint)_55%,var(--k-panel))] max-md:pl-4",
    "before:pointer-events-none before:absolute before:inset-y-3 before:left-3 before:w-px before:bg-line/60 before:[overflow-anchor:none] max-md:before:left-2",
)

/**
 * A change, or what happened to the code or a comment: one line of text, 24px high, with its dot on the timeline
 * beside its first line. A run of them reads as one block; a comment card stands 8px off it. Faded, its colours are
 * softened, except a change of status (`loud`); hovered, focused or tapped, it has them all back.
 */
export const lineLook = cn(
    "relative mb-0.5 ml-2 flex min-h-6 items-start rounded-md pr-1 pl-2 text-xs/6 text-ink-faint outline-none [li:not([data-event])+&]:-mt-1",
    "before:absolute before:top-1.75 before:-left-5.5 before:size-2.5 before:rounded-full before:bg-line-strong before:ring-2 before:ring-panel max-md:before:-left-5",
    "[&_strong]:font-semibold [&_strong]:text-ink-soft",
    "in-data-faded:not-data-loud:text-(--ink-fade) in-data-faded:not-data-loud:before:bg-line in-data-faded:not-data-loud:[&_.text-ink-soft]:text-ink-faint in-data-faded:not-data-loud:[&_strong]:font-medium in-data-faded:not-data-loud:[&_strong]:text-ink-faint in-data-faded:not-data-loud:[&>div]:opacity-70 in-data-faded:not-data-loud:[&>div]:saturate-20",
    "focus-within:bg-hover focus-within:text-ink-faint focus-within:before:bg-primary focus-within:[&_.text-ink-soft]:text-ink-soft focus-within:[&_strong]:font-semibold focus-within:[&_strong]:text-ink focus-within:[&>div]:opacity-100 focus-within:[&>div]:saturate-100",
    "hover:bg-hover hover:text-ink-faint hover:before:bg-primary hover:[&_.text-ink-soft]:text-ink-soft hover:[&_strong]:font-semibold hover:[&_strong]:text-ink hover:[&>div]:opacity-100 hover:[&>div]:saturate-100",
)

/** The card of a comment: a header row, a line, the text and the reactions. */
export const postLook = "min-w-0 flex-1 rounded-lg border border-line bg-panel"
export const postHead = cn(
    "flex min-h-9 items-center gap-2 rounded-t-lg border-b border-line bg-sub px-3 py-1 text-sm text-ink-faint [&_strong]:font-semibold [&_strong]:text-ink",
)
export const postBody = "px-3 py-2.5 [&_.kam-prose]:my-0"

export const repliesLook = cn(
    "mt-2 ml-5 grid grid-cols-1 gap-2 border-l-2 border-line pl-3 [&>ol]:grid [&>ol]:grid-cols-1 [&>ol]:gap-2 [&>ol>li]:mb-0",
)

export const propertyGrid = cn(
    "grid auto-rows-[minmax(27px,auto)] grid-cols-[96px_minmax(0,1fr)] items-center gap-y-1 max-[721px]:grid-cols-[98px_minmax(0,1fr)] [&>span]:flex",
)

// The type, cycle and module pickers have no box.
const typed = "[&_[data-look=pick]:is([name=type],[name=cycle],[name=module])]"
export const propertyParts =
    "[&>label.contents>span]:flex [&>label.contents>span]:items-center [&>label.contents>span]:gap-1.75 [&>label.contents>span]:text-ink-faint [&>label.contents>span_svg]:size-3.75 [&>span]:items-center [&>span]:gap-1.75 [&>span]:text-ink-faint [&>span_svg]:size-3.75 **:data-[look=pick]:max-w-full **:data-[look=pick]:min-w-0 [&_input[type=date]]:m-0 [&_input[type=date]]:w-34.5 [&_input[type=date]]:border-transparent [&_input[type=date]]:bg-transparent [&_input[type=date]]:px-1.25 [&_input[type=date]]:py-0.5 [&_input[type=date]:hover]:border-line-strong " +
    `${typed}:border-transparent ${typed}:bg-transparent ${typed}:px-1 [&_[data-look=pick]:is([name=type],[name=cycle],[name=module]):hover]:bg-hover`

export const foldLook = "mb-3 inline-flex items-center gap-1 text-xs text-primary-text"

/**
 * An entry off screen skips layout and paint until it comes near, as the board's cards do. Not while it holds a form
 * or the focus, whose menus would be clipped.
 */
export const farLook =
    "[contain-intrinsic-size:auto_120px] [&:not(:has(form,:focus-within))]:[content-visibility:auto]"

/** What lies over the ends of the feed: a fade from the panel to nothing, so the entries pass under it softly. */
const fade =
    "pointer-events-none absolute inset-x-0 h-6 from-panel to-transparent opacity-0 transition-opacity duration-150"

/** The title and the tabs row, which stay over the feed; once it has scrolled, they stand a little above it. */
export const feedHead = (scrolled: boolean) =>
    cn(
        "relative z-10 flex-none bg-panel transition-shadow duration-150",
        "after:pointer-events-none after:absolute after:inset-x-0 after:top-full after:h-6 after:bg-linear-to-b after:from-panel after:to-transparent after:opacity-0 after:transition-opacity after:duration-150",
        scrolled && "shadow-raised after:opacity-100",
    )

/** The fade at the end of the feed, above the composer, while newer entries lie below. */
export const feedFoot = (more: boolean) =>
    cn(fade, "bottom-0 bg-linear-to-t", more && "opacity-100")

/** The one width of the dialogs that add to an item: a sub-item, linked items, a relation, code. */
export const addDialogSize = "md" as const
