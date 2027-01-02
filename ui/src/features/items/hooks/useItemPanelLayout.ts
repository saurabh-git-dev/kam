import { useRef, useState, type RefObject } from "react"
import { useShortcuts } from "../../../shared/keyboard/useShortcuts"
import { tabInAddress, type FeedFilter, type PanelTab } from "../feedFilters"

/**
 * The tab of the item's main column, and the filter of its feed, which stays as it was while the description is
 * shown. The address names the tab, so a link opens it; a change adds no step to go back through. `writing` is set
 * while the description tab was opened to be edited, a new number each time so the editor opens afresh, and is 0
 * once the person picks a tab themselves.
 */
export function useItemPanelLayout() {
    const [tab, setShown] = useState<PanelTab>(tabInAddress)
    const [filter, setFeedFilter] = useState<FeedFilter>(() =>
        tab === "Description" ? "Activity" : tab,
    )
    const requests = useRef(0)
    const [writing, setWriting] = useState(0)
    const setTab = (next: PanelTab) => {
        setShown(next)
        setWriting(0)
        if (next !== "Description") setFeedFilter(next)
        const address = new URL(location.href)
        if (!address.searchParams.has("item")) return
        address.searchParams.set("tab", next.toLowerCase())
        history.replaceState(history.state, "", address.pathname + address.search + address.hash)
    }
    return {
        tab,
        setTab,
        filter,
        setFilter: setTab,
        writing,
        editDescription: () => {
            setTab("Description")
            requests.current += 1
            setWriting(requests.current)
        },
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
}: {
    dialog: RefObject<HTMLDivElement | null>
    canEdit: boolean
}) {
    function focusProperty(name: string) {
        const target = dialog.current?.querySelector<HTMLElement>('[name="' + name + '"]:enabled')
        target?.focus()
        if (target instanceof HTMLButtonElement) target.click()
    }
    useShortcuts(
        Object.fromEntries(
            Object.entries(properties).map(([id, name]) => [id, () => focusProperty(name)]),
        ),
        { enabled: canEdit, within: dialog },
    )
}
