import { cn } from "@kam/ui"
import { useLayoutEffect, useRef, useState, type ReactNode, type RefObject } from "react"

/**
 * A comment box: one row to start, growing a row at a time with the text to eight, then scrolling. Its tools show only
 * while it has the focus, over its top edge, so neither the box nor what is above it moves. Its buttons sit in its
 * bottom corner, and the text flows around them.
 */
export const commentBox = cn(
    "relative overflow-visible focus-within:border-primary data-open:rounded-t-none data-open:border-primary data-open:border-t-transparent",
    // The text is not a box of its own, so it can flow around the corner's buttons.
    "[&_.tiptap]:max-h-none! [&_.tiptap]:min-h-0! [&_.tiptap]:overflow-visible! [&_.tiptap]:pt-2! [&_.tiptap]:pr-2! [&_.tiptap]:pb-1.5! [&_.tiptap]:pl-3!",
)

/** The tools over the box's top edge, joined to it, with a soft edge over what lies above. */
const barLook = cn(
    "absolute inset-x-0 bottom-full z-20 -mx-px rounded-t-lg border border-b-0 border-primary bg-panel",
    "before:pointer-events-none before:absolute before:inset-x-0 before:bottom-full before:h-2 before:bg-linear-to-t before:from-line before:to-transparent",
    "*:[[role=toolbar]]:flex-nowrap *:[[role=toolbar]]:overflow-hidden",
)

// Where a menu or a form the tools opened lives, outside the box.
const popups = "[role=menu], [role=listbox], [data-slot=popover-content], [data-slot=menu-content]"

/**
 * Whether the tools show: while the focus is in the box, or in a menu or popover it opened. They stay while the focus
 * moves between the two.
 */
export function useCommentBoxOpen(root: RefObject<HTMLElement | null>) {
    const [open, setOpen] = useState(false)
    const onFocus = () => setOpen(true)
    const onBlur = () =>
        // The next element has the focus once this event is over.
        requestAnimationFrame(() => {
            const now = document.activeElement
            const inside = !!now && (!!root.current?.contains(now) || !!now.closest(popups))
            setOpen(inside)
        })
    return { open, onFocus, onBlur }
}

/** The tools of a comment box, or the tools as they are in another box. */
export function CommentBar({
    boxed,
    open,
    children,
}: {
    boxed: boolean
    open: boolean
    children: ReactNode
}) {
    if (!boxed) return children
    return (
        <div className={barLook} hidden={!open}>
            {children}
        </div>
    )
}

/** Eight rows of the prose's line, and the text's padding. */
const most = "calc(" + 8 * 1.65 + "em + 3.5 * var(--spacing))"

/**
 * The box's text, which scrolls past eight rows, with the `corner` buttons floating at the end of it: a spacer as
 * tall as the text above them pushes them down to its last row, so only the rows beside them are shorter.
 */
export function CommentText({ corner, children }: { corner: ReactNode; children: ReactNode }) {
    const text = useRef<HTMLDivElement>(null)
    const buttons = useRef<HTMLDivElement>(null)
    const words = useRef<HTMLDivElement>(null)
    const [spacer, setSpacer] = useState(0)
    useLayoutEffect(() => {
        const area = text.current
        const end = buttons.current
        const content = words.current
        if (!area || !end || !content || typeof ResizeObserver === "undefined") return
        const place = () => {
            // Moving the buttons down can change where the text wraps, so it settles in a few steps.
            let next = 0
            for (let step = 0; step < 4; step += 1) {
                // The text's own height: the floats hang out of it, so they do not count.
                const want = Math.max(0, Math.round(content.offsetHeight - end.offsetHeight - 4))
                if (want === next) break
                next = want
                area.style.setProperty("--corner", next + "px")
            }
            setSpacer(next)
        }
        const sized = new ResizeObserver(place)
        sized.observe(content)
        place()
        return () => sized.disconnect()
    }, [])
    return (
        <div
            ref={text}
            className="relative slim-scrollbar overflow-y-auto"
            style={{ maxHeight: most, ["--corner" as string]: spacer + "px" }}
        >
            <span aria-hidden className="float-right h-(--corner) w-0" />
            <div
                ref={buttons}
                className="float-right clear-right mt-0.5 mr-0.5 ml-2 flex items-center gap-1"
            >
                {corner}
            </div>
            <div ref={words}>{children}</div>
        </div>
    )
}
