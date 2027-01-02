import { useState, type RefObject } from "react"
import { useShortcuts } from "../../../shared/keyboard/useShortcuts"
import { filterInAddress, filterName, type FeedFilter } from "../feedFilters"

/** The filter of the item's feed. The address names it, so a link opens it; a change adds no step to go back through. */
export function useItemPanelLayout() {
    const [filter, setShown] = useState<FeedFilter>(filterInAddress)
    const setFilter = (next: FeedFilter) => {
        setShown(next)
        const address = new URL(location.href)
        if (!address.searchParams.has("item")) return
        address.searchParams.set("tab", filterName(next))
        history.replaceState(history.state, "", address.pathname + address.search + address.hash)
    }
    return { filter, setFilter }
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
