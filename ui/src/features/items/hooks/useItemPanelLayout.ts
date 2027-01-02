import { useState, type KeyboardEvent, type RefObject } from "react"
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

const shortcuts: Record<string, string> = {
    s: "state",
    p: "priority",
    a: "assignee",
    l: "label",
    d: "dueDate",
}

export function useItemPanelShortcuts({
    dialog,
    canEdit,
}: {
    dialog: RefObject<HTMLDivElement | null>
    canEdit: boolean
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
        const target = dialog.current?.querySelector<HTMLElement>('[name="' + name + '"]:enabled')
        target?.focus()
        if (target instanceof HTMLButtonElement) target.click()
    }
}
