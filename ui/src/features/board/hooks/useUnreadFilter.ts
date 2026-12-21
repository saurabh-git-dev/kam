import { useLocation } from "@tanstack/react-router"
import { useState } from "react"
import type { LiveChange } from "../liveChanges"

const has = (search: string) => new URLSearchParams(search).get("unread") === "1"

export const useUnreadInAddress = () =>
    useLocation({ select: (location) => has(location.searchStr) })

export function leaveUnread() {
    const url = new URL(location.href)
    url.searchParams.delete("unread")
    if (url.href !== location.href) history.replaceState(history.state, "", url)
}

/**
 * The items of the Unread filter, or nothing while it is off. One that is read stays until the filter is left, so
 * the list does not move under the person who goes through it.
 */
export function useUnreadItems(on: boolean, unread: LiveChange[]) {
    const [items, setItems] = useState<ReadonlySet<string>>(new Set())
    if (on && unread.some((one) => !items.has(one.itemId)))
        setItems(new Set([...items, ...unread.map((one) => one.itemId)]))
    if (!on && items.size) setItems(new Set())
    return on ? items : undefined
}
