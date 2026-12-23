import { keepPreviousData, useQuery } from "@tanstack/react-query"
import { boardOptions, projectKeys } from "../../../shared/api/hooks/projects"
import { boardQuery } from "../boardRequest"
import type { Unread } from "../liveChanges"
import type { Board } from "./useBoardData"

// No item has this status, so the server answers with the unread items only: they come whatever the filters.
const unreadOnly = boardQuery({
    search: "",
    label: "",
    assignee: "",
    state: "none",
    cycle: "",
    module: "",
    priority: "",
    mine: false,
    older: {},
    planned: false,
    unread: true,
})

/**
 * The items with a new update that the board has not loaded, such as older closed work. An inbox entry does not say
 * which column its item is in, so they are asked for, and only when there are any. When that fails they have no dot
 * until the board asks again.
 */
export function useUnloadedUpdates({
    workspace,
    projectKey,
    items,
    highlights,
}: {
    workspace: string
    projectKey: string
    /** The loaded items, or nothing while there is no need to look for others. */
    items: Board["items"] | undefined
    highlights: Map<string, Unread>
}): Board | undefined {
    const loaded = new Set(items?.map((item) => item.id))
    const missing = items ? [...highlights.keys()].filter((id) => !loaded.has(id)).toSorted() : []
    const answer = useQuery({
        queryKey: projectKeys.board(workspace, projectKey, unreadOnly, missing.join()),
        queryFn: boardOptions(workspace, projectKey, unreadOnly).queryFn,
        enabled: missing.length > 0,
        placeholderData: keepPreviousData,
    }).data
    if (!answer || !missing.length) return undefined
    return { ...answer, items: answer.items.filter((item) => missing.includes(item.id)) }
}
