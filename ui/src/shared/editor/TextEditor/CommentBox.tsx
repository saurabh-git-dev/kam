import { cn } from "@kam/ui"
import { useLayoutEffect, useRef, useState, type ReactNode, type RefObject } from "react"
import type { SizeBounds } from "../EditorSize"

/**
 * A comment box: three rows on a desktop and one on a touch screen to start, growing a row at a time with the text to
 * eight, then scrolling. Its tools show only while it has the focus, over its top edge, so neither the box nor what is
 * above it moves. Its buttons sit in its bottom corner, beside the last row. The heights, edges and the room kept for
 * the buttons are in comment-box.css, under `comment-box`.
 */
// oxlint-disable-next-line better-tailwindcss/no-unknown-classes -- the box's rules in comment-box.css find it by its name
export const commentBox = cn("comment-box relative overflow-visible")

/** The heights the drag handle may give the box's text: from its first rows to eight, as comment-box.css sets them. */
export const commentBounds: SizeBounds = (root) => {
    const text = root?.querySelector<HTMLElement>(".comment-text .tiptap")
    const style = text && getComputedStyle(text)
    const rows = Number(style?.getPropertyValue("--rows")) || 1
    const padding = style ? parseFloat(style.paddingTop) + parseFloat(style.paddingBottom) : NaN
    const least = Math.round(rows * parseFloat(style?.lineHeight ?? "") + padding)
    const most = Math.round(
        parseFloat(getComputedStyle(text?.parentElement ?? document.body).maxHeight),
    )
    // Before it is laid out.
    if (!(least > 0) || !(most >= least)) return { least: 60, most: 240 }
    return { least, most }
}

/** The tools over the box's top edge, joined to it. Nothing shades its edge: the box has one border, and only one. */
const barLook = cn(
    "absolute inset-x-0 bottom-full z-20 -mx-px rounded-t-lg border bg-panel",
    "**:[[role=toolbar]]:flex-nowrap **:[[role=toolbar]]:overflow-hidden",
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

/**
 * The top of a comment box, joined to it over its top edge: the `top` strip, such as whom the box answers, and under
 * it the tools while they show. It grows upwards, so the text stays where it is. In another box, the tools as they are.
 */
export function CommentBar({
    boxed,
    open,
    top,
    children,
}: {
    boxed: boolean
    open: boolean
    top?: ReactNode
    children: ReactNode
}) {
    const bar = useRef<HTMLDivElement>(null)
    useLayoutEffect(() => {
        const shown = bar.current
        const box = shown?.parentElement
        if (!shown || !box || typeof ResizeObserver === "undefined") return
        // The drag handle of a box that grows upwards stands on the top of all of it.
        const measure = () => box.style.setProperty("--bar", shown.offsetHeight + "px")
        const sized = new ResizeObserver(measure)
        sized.observe(shown)
        measure()
        return () => sized.disconnect()
    }, [boxed])
    if (!boxed) return children
    return (
        // oxlint-disable-next-line better-tailwindcss/no-unknown-classes -- its edge takes the box's colour in comment-box.css
        <div ref={bar} className={cn("comment-bar", barLook)} hidden={!open && !top}>
            {top}
            <div hidden={!open} className={cn(!!top && "border-t border-line")}>
                {children}
            </div>
        </div>
    )
}

/**
 * The box's text, which scrolls past eight rows, with the `corner` buttons at the end of it, beside its last row. The
 * last row keeps clear of them; the rows above run to the edge.
 */
export function CommentText({ corner, children }: { corner: ReactNode; children: ReactNode }) {
    return (
        // oxlint-disable-next-line better-tailwindcss/no-unknown-classes -- comment-box.css sets its height in rows
        <div className="comment-text relative slim-scrollbar overflow-y-auto">
            <div className="relative">
                {children}
                <div data-corner className="absolute right-2 bottom-2 flex items-center gap-1">
                    {corner}
                </div>
            </div>
        </div>
    )
}
