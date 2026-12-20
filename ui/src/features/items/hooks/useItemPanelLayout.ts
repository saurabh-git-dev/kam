import { useEffect, useState, type KeyboardEvent, type RefObject } from "react"
import type { ItemTab } from "../components/ItemPanel/context"
import { tabInAddress, tabName } from "./itemTabs"

// Whether the person chose the split view or the sidebar. This browser keeps it for every item.
const key = "kam.itemLayout"

function chosen(): boolean | null {
    const saved = localStorage.getItem(key)
    return saved === "split" ? true : saved === "sidebar" ? false : null
}

/**
 * How the panel is laid out. A wide window splits it into the overview and the tabs, which the person can change;
 * their choice stays for the next item and after a reload.
 */
export function useItemPanelLayout() {
    const [width, setWidth] = useState(innerWidth)
    const [expanded, setExpanded] = useState(chosen)
    const split = width >= 1024 && (expanded ?? width >= 1200)
    const [tab, setShown] = useState<ItemTab>(tabInAddress)
    const current: ItemTab = split && tab === "Overview" ? "Comments" : tab
    // The address names the tab, so a link opens it; switching tabs adds no step to go back through.
    const setTab = (next: ItemTab) => {
        setShown(next)
        const address = new URL(location.href)
        if (!address.searchParams.has("item")) return
        address.searchParams.set("tab", tabName(next))
        history.replaceState(history.state, "", address.pathname + address.search + address.hash)
    }
    useEffect(() => {
        const resize = () => setWidth(innerWidth)
        window.addEventListener("resize", resize)
        return () => window.removeEventListener("resize", resize)
    }, [])
    return {
        split,
        canSplit: width >= 1024,
        toggleSplit: () => {
            if (split) setTab(current)
            setExpanded(!split)
            localStorage.setItem(key, split ? "sidebar" : "split")
        },
        current,
        setTab,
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
