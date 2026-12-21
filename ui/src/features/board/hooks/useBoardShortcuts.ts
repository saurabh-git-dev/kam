import { useEffect, useLayoutEffect, useRef } from "react"
import type { Layout } from "../../items/boardDisplay"

export function boardShortcuts({
    focusSearch,
    setLayout,
    create,
}: {
    focusSearch: () => void
    setLayout: (layout: Layout) => void
    /** Only for people who may create items. */
    create?: () => void
}): Record<string, () => void> {
    const shortcuts: Record<string, () => void> = {
        "/": focusSearch,
        "1": () => setLayout("board"),
        "2": () => setLayout("list"),
        "3": () => setLayout("table"),
        "4": () => setLayout("calendar"),
        "5": () => setLayout("timeline"),
    }
    if (create) shortcuts.c = create
    return shortcuts
}

export function useBoardShortcuts(active: boolean, actions: Parameters<typeof boardShortcuts>[0]) {
    const latest = useRef(actions)
    useLayoutEffect(() => {
        latest.current = actions
    })
    useEffect(() => {
        if (!active) return
        function shortcut(event: KeyboardEvent) {
            if (
                event.defaultPrevented ||
                event.isComposing ||
                event.repeat ||
                event.altKey ||
                document.querySelector("dialog[open], [data-item-sheet]")
            )
                return
            if (
                event.ctrlKey ||
                event.metaKey ||
                event.shiftKey ||
                (event.target instanceof HTMLElement &&
                    (event.target.isContentEditable ||
                        event.target.closest("input,textarea,select")))
            )
                return
            const act = boardShortcuts(latest.current)[event.key]
            if (act) {
                event.preventDefault()
                act()
            }
        }
        window.addEventListener("keydown", shortcut)
        return () => window.removeEventListener("keydown", shortcut)
    }, [active])
}
