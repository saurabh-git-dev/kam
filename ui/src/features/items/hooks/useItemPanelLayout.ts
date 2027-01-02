import { useEffect, useState, type RefObject } from "react"
import { useShortcuts } from "../../../shared/keyboard/useShortcuts"
import type { ItemTab } from "../components/ItemPanel/context"
import { tabInAddress, tabName } from "../itemTabs"

const key = "kam.itemLayout"

function chosen(): boolean | null {
    const saved = localStorage.getItem(key)
    return saved === "split" ? true : saved === "sidebar" ? false : null
}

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

const properties = {
    "item-state": "state",
    "item-priority": "priority",
    "item-assignee": "assignee",
    "item-label": "label",
    "item-due-date": "dueDate",
} as const

/** The keys that open a property of the item, while a key is pressed inside its panel. */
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
    function focusProperty(name: string) {
        if (!split) setTab("Overview")
        requestAnimationFrame(() => {
            const target = dialog.current?.querySelector<HTMLElement>(
                '[name="' + name + '"]:enabled',
            )
            target?.focus()
            if (target instanceof HTMLButtonElement) target.click()
        })
    }
    useShortcuts(
        Object.fromEntries(
            Object.entries(properties).map(([id, name]) => [id, () => focusProperty(name)]),
        ),
        { enabled: canEdit, within: dialog },
    )
}
