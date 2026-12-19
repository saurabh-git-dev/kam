import { useEffect, useState, type KeyboardEvent, type RefObject } from "react"
import type { ItemTab } from "../components/ItemPanel/context"

/**
 * How the panel is laid out. A wide window splits it into the overview and the tabs, which the person can change;
 * the properties are compact unless the person chose otherwise.
 */
export function useItemPanelLayout() {
    const [width, setWidth] = useState(innerWidth)
    const [expanded, setExpanded] = useState<boolean | null>(null)
    const split = width >= 1024 && (expanded ?? width >= 1200)
    const [tab, setTab] = useState<ItemTab>("Overview")
    const current: ItemTab = split && tab === "Overview" ? "Comments" : tab
    useEffect(() => {
        const resize = () => setWidth(innerWidth)
        window.addEventListener("resize", resize)
        return () => window.removeEventListener("resize", resize)
    }, [])
    const [compact, setCompact] = useState(
        () => localStorage.getItem("kam.properties") !== "expanded",
    )
    return {
        split,
        canSplit: width >= 1024,
        toggleSplit: () => {
            if (split) setTab(current)
            setExpanded(!split)
        },
        current,
        setTab,
        compact,
        setCompact,
    }
}

const shortcuts: Record<string, string> = {
    s: "state",
    p: "priority",
    a: "assignee",
    l: "label",
    d: "dueDate",
}

/** S, P, A, L and D open the status, priority, assignees, labels and due date, outside fields that take text. */
export function useItemPanelShortcuts({
    dialog,
    canEdit,
    split,
    setTab,
}: {
    dialog: RefObject<HTMLDivElement | null>
    canEdit: boolean
    split: boolean
    setTab: (tab: ItemTab) => void
}) {
    return function focusProperty(event: KeyboardEvent<HTMLDivElement>) {
        if (
            !canEdit ||
            event.altKey ||
            event.ctrlKey ||
            event.metaKey ||
            event.shiftKey ||
            event.nativeEvent.isComposing ||
            !(event.target instanceof HTMLElement) ||
            !dialog.current?.contains(event.target) ||
            event.target.isContentEditable ||
            event.target.closest("input,textarea,select")
        )
            return
        const name = shortcuts[event.key]
        if (!name) return
        event.preventDefault()
        if (!split) setTab("Overview")
        requestAnimationFrame(() => {
            const target = dialog.current?.querySelector<HTMLElement>(
                '[name="' + name + '"]:enabled',
            )
            target?.focus()
            if (target instanceof HTMLButtonElement) target.click()
        })
    }
}
