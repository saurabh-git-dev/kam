import { useQuery, useQueryClient } from "@tanstack/react-query"
import { useState } from "react"
import { inboxOptions, setInboxSeenOptions } from "../../../shared/api/hooks/inbox"
import { projectKeys } from "../../../shared/api/hooks/projects"
import { useAction } from "../../../shared/api/useAction"
import { groupByItem, itemKey, sentence, type Notice } from "../noticeText"

export const filters = ["All", "Unread", "Mentions", "Assignments", "Comments"] as const
type Filter = (typeof filters)[number]

/** Whether a notice is one the filter shows. */
function shows(filter: Filter, n: Notice) {
    if (filter === "Unread") return !n.seen
    if (filter === "Mentions") return n.mentioned
    if (filter === "Comments") return n.field === "comment"
    if (filter === "Assignments") return ["assignee", "also assigned", "created"].includes(n.field)
    return true
}

/** The person's notices, filtered and searched, by item, and marking them read or unread. */
export function useInbox(workspace: string) {
    const [filter, setFilter] = useState<Filter>("All")
    const [query, setQuery] = useState("")
    const client = useQueryClient()
    const inbox = inboxOptions(workspace)
    const notices = useQuery({ ...inbox, refetchInterval: 15000 })
    const update = useAction({ ...setInboxSeenOptions() }, [], (_, input) => {
        // Shown at once, and read again for what others did meanwhile.
        client.setQueryData<Notice[]>(inbox.queryKey, (prev) =>
            prev?.map((n) => (input.ids.includes(n.activityId) ? { ...n, seen: !!input.seen } : n)),
        )
        void client.invalidateQueries({ queryKey: inbox.queryKey })
        void client.invalidateQueries({ queryKey: projectKeys.unread(workspace) })
    })
    const rows = notices.data ?? []
    const words = query.trim().toLowerCase()
    const visible = rows.filter(
        (n) =>
            shows(filter, n) &&
            [itemKey(n), n.title, n.projectName, sentence(n)]
                .join(" ")
                .toLowerCase()
                .includes(words),
    )
    return {
        filter,
        setFilter,
        query,
        setQuery,
        notices,
        update,
        rows,
        unread: rows.filter((n) => !n.seen).length,
        visible,
        groups: groupByItem(visible),
        pending: visible.filter((n) => !n.seen).map((n) => n.activityId),
        /** Shows every notice again. */
        reset() {
            setFilter("All")
            setQuery("")
        },
    }
}

export type Inbox = ReturnType<typeof useInbox>
