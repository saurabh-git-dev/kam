import type { InboxEntry, PageOfInboxEntry } from "@kam/api"
import {
    useInfiniteQuery,
    useQuery,
    useQueryClient,
    type InfiniteData,
} from "@tanstack/react-query"
import { useLocation, useRouter } from "@tanstack/react-router"
import { useState } from "react"
import {
    inboxEntriesOptions,
    inboxKeys,
    inboxUnreadOptions,
    readAllEntriesOptions,
    setEntriesSeenOptions,
} from "../../../shared/api/hooks/inbox"
import { projectKeys } from "../../../shared/api/hooks/projects"
import { useAction } from "../../../shared/api/useAction"

export const filters = ["Unread", "All"] as const
type Filter = (typeof filters)[number]

/** The inbox opens on Unread; ?show=all in the address keeps All across a reload or a link. */
const filterIn = (search: string): Filter =>
    new URLSearchParams(search).get("show") === "all" ? "All" : "Unread"

/**
 * The entries of one kind that show as one row, newest first: those with the same group, wherever they are in the
 * list. The row stands where its newest entry is.
 */
export function groupEntries(entries: InboxEntry[]) {
    const groups = new Map<string, InboxEntry[]>()
    for (const entry of entries) {
        const key = entry.group ? entry.kind + " " + entry.group : "entry " + entry.id
        const group = groups.get(key)
        if (group) group.push(entry)
        else groups.set(key, [entry])
    }
    return Array.from(groups.values())
}

export function useInbox(workspace: string) {
    const filter = useLocation({ select: (place) => filterIn(place.searchStr) })
    const router = useRouter()
    const setFilter = (next: Filter) => {
        const url = new URL(location.href)
        if (next === "All") url.searchParams.set("show", "all")
        else url.searchParams.delete("show")
        router.history.replace(url.pathname + url.search + url.hash)
    }
    const [query, setQuery] = useState("")
    const client = useQueryClient()
    const entries = useInfiniteQuery({
        ...inboxEntriesOptions(workspace, filter === "Unread"),
        refetchInterval: 15000,
    })
    // The same number as the inbox's in the menu: every unread entry, also on pages not loaded.
    const unread = useQuery(inboxUnreadOptions(workspace))
    const refresh = () => {
        void client.invalidateQueries({ queryKey: inboxKeys.inbox(workspace) })
        void client.invalidateQueries({ queryKey: projectKeys.unread(workspace) })
    }
    const update = useAction({ ...setEntriesSeenOptions() }, [], (_, input) => {
        // Shown at once, in either tab, and read again for what others did meanwhile.
        client.setQueriesData<InfiniteData<PageOfInboxEntry>>(
            { queryKey: [...inboxKeys.inbox(workspace), "entries"] },
            (prev) =>
                prev && {
                    ...prev,
                    pages: prev.pages.map((page) => ({
                        ...page,
                        items: page.items.map((entry) =>
                            input.ids.includes(entry.id) ? { ...entry, seen: !!input.seen } : entry,
                        ),
                    })),
                },
        )
        refresh()
    })
    const readAll = useAction({ ...readAllEntriesOptions() }, [], refresh)
    const rows = entries.data?.pages.flatMap((page) => page.items) ?? []
    const words = query.trim().toLowerCase()
    const visible = rows.filter((entry) =>
        [entry.title, entry.text].join(" ").toLowerCase().includes(words),
    )
    return {
        workspace,
        filter,
        setFilter,
        query,
        setQuery,
        entries,
        update,
        readAll,
        refresh,
        rows,
        unread: unread.data ?? 0,
        visible,
        groups: groupEntries(visible),
        pending: visible.filter((entry) => !entry.seen).map((entry) => entry.id),
        reset() {
            setFilter("All")
            setQuery("")
        },
    }
}

export type Inbox = ReturnType<typeof useInbox>
