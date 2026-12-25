import {
    useInfiniteQuery,
    useQuery,
    useQueryClient,
    type InfiniteData,
} from "@tanstack/react-query"
import type { PageOfListInboxRow } from "@kam/api"
import { useState } from "react"
import {
    inboxKeys,
    inboxOptions,
    readAllInboxOptions,
    setInboxSeenOptions,
} from "../../../shared/api/hooks/inbox"
import { projectChangeCountsOptions, projectKeys } from "../../../shared/api/hooks/projects"
import { useAction } from "../../../shared/api/useAction"
import { groupByItem, itemKey, sentence } from "../noticeText"

export const filters = ["All", "Unread"] as const
type Filter = (typeof filters)[number]

export function useInbox(workspace: string) {
    const [filter, setFilter] = useState<Filter>("All")
    const [query, setQuery] = useState("")
    const client = useQueryClient()
    const notices = useInfiniteQuery({
        ...inboxOptions(workspace, filter === "Unread"),
        refetchInterval: 15000,
    })
    // The same number as the inbox's in the menu: every unread entry, also on pages not loaded.
    const counts = useQuery(projectChangeCountsOptions(workspace))
    const refresh = () => {
        void client.invalidateQueries({ queryKey: inboxKeys.inbox(workspace) })
        void client.invalidateQueries({ queryKey: projectKeys.unread(workspace) })
    }
    const update = useAction({ ...setInboxSeenOptions() }, [], (_, input) => {
        // Shown at once, in either tab, and read again for what others did meanwhile.
        client.setQueriesData<InfiniteData<PageOfListInboxRow>>(
            { queryKey: inboxKeys.inbox(workspace) },
            (prev) =>
                prev && {
                    ...prev,
                    pages: prev.pages.map((page) => ({
                        ...page,
                        items: page.items.map((n) =>
                            input.ids.includes(n.activityId) ? { ...n, seen: !!input.seen } : n,
                        ),
                    })),
                },
        )
        refresh()
    })
    const readAll = useAction({ ...readAllInboxOptions() }, [], refresh)
    const rows = notices.data?.pages.flatMap((page) => page.items) ?? []
    const words = query.trim().toLowerCase()
    const visible = rows.filter((n) =>
        [itemKey(n), n.title, n.projectName, sentence(n)].join(" ").toLowerCase().includes(words),
    )
    let unread = 0
    for (const count of counts.data?.values() ?? []) unread += count
    return {
        filter,
        setFilter,
        query,
        setQuery,
        notices,
        update,
        readAll,
        rows,
        unread,
        visible,
        groups: groupByItem(visible),
        pending: visible.filter((n) => !n.seen).map((n) => n.activityId),
        reset() {
            setFilter("All")
            setQuery("")
        },
    }
}

export type Inbox = ReturnType<typeof useInbox>
