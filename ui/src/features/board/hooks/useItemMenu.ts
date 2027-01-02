import { useState, type MouseEvent } from "react"

type Anchor = Element | { x: number; y: number }

/** The menu of one item, opened with "." on the focused card or row, or with a right-click on it. */
export function useItemMenu() {
    const [target, setTarget] = useState<{ id: string; anchor: Anchor } | null>(null)
    return {
        target,
        close: () => setTarget(null),
        /** Opens beside the card or row that has the focus, or else the one under the pointer. */
        openFocused() {
            const card =
                document.activeElement?.closest("[data-item-id]") ??
                document.querySelector("[data-item-id]:hover")
            const id = card?.getAttribute("data-item-id")
            if (card && id) setTarget({ id, anchor: card })
        },
        /** For onContextMenu of a card or row: opens at the pointer in place of the browser's menu. */
        openAtPointer(id: string) {
            return (event: MouseEvent) => {
                if ((event.target as Element).closest("input,textarea,[contenteditable]")) return
                event.preventDefault()
                setTarget({ id, anchor: { x: event.clientX, y: event.clientY } })
            }
        },
    }
}
