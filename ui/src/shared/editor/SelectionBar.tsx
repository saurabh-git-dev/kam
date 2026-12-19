import { useCallback, useLayoutEffect, useRef, type ReactNode } from "react"
import type { Editor } from "@tiptap/react"

/** Tools next to the selected text. The top layer keeps them whole where a panel would cut them off. */
export function SelectionBar({ editor, children }: { editor: Editor; children: ReactNode }) {
    const ends = useCallback(() => {
        if (editor.isDestroyed) return null
        const { from, to } = editor.state.selection
        return { first: editor.view.coordsAtPos(from), last: editor.view.coordsAtPos(to) }
    }, [editor])
    const watch = useCallback(
        (place: () => void) => {
            editor.on("transaction", place)
            return () => void editor.off("transaction", place)
        },
        [editor],
    )
    return (
        <TextBar ends={ends} watch={watch}>
            {children}
        </TextBar>
    )
}

type Edge = { top: number; bottom: number; left: number }
/** Tools beside a piece of text, wherever it is. Pass functions that stay the same while the text does. */
export function TextBar({
    ends,
    watch,
    children,
}: {
    ends: () => { first: Edge; last: Edge } | null
    watch?: (place: () => void) => () => void
    children: ReactNode
}) {
    const bar = useRef<HTMLDivElement>(null)
    useLayoutEffect(() => {
        const node = bar.current!
        node.showPopover()
        function place() {
            const edges = ends()
            if (!edges) return
            const { first, last } = edges
            const { width, height } = node.getBoundingClientRect()
            const above = first.top - height - 8
            // Phones show their own copy and paste bar above the text.
            const below = above < 8 || matchMedia("(hover: none)").matches
            node.style.top =
                Math.min(below ? last.bottom + 8 : above, innerHeight - height - 8) + "px"
            node.style.left =
                Math.max(
                    8,
                    Math.min(first.left, document.documentElement.clientWidth - width - 8),
                ) + "px"
            node.style.visibility = last.bottom < 0 || first.top > innerHeight ? "hidden" : ""
        }
        place()
        const sized = new ResizeObserver(place)
        sized.observe(node)
        const stop = watch?.(place)
        addEventListener("scroll", place, true)
        addEventListener("resize", place)
        return () => {
            sized.disconnect()
            stop?.()
            removeEventListener("scroll", place, true)
            removeEventListener("resize", place)
        }
    }, [ends, watch])
    return (
        <div
            ref={bar}
            popover="manual"
            className="fixed inset-auto m-0 max-w-[calc(100vw-16px)] rounded-[8px] border border-line bg-popover p-0 text-foreground shadow-[0_8px_24px_#0003]"
        >
            {children}
        </div>
    )
}
