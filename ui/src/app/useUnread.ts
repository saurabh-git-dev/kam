import { useQuery } from "@tanstack/react-query"
import { inboxUnreadOptions, liveChangesOptions } from "../shared/api/hooks/inbox"
import { projectChangeCountsOptions } from "../shared/api/hooks/projects"

/**
 * How many inbox entries are unread: in all, of every kind the person may read, and by project for the item changes.
 */
export function useUnread(workspace: string) {
    const total = useQuery({ ...inboxUnreadOptions(workspace), refetchInterval: 60000 })
    const counts = useQuery({ ...projectChangeCountsOptions(workspace), refetchInterval: 60000 })
    // Someone who turned changes on the board off sees no numbers on the projects either.
    const board = useQuery({ ...liveChangesOptions(workspace), staleTime: Infinity })
    return {
        unread: total.data ?? 0,
        inProject: (key: string) =>
            board.data?.showOnBoard === false ? 0 : (counts.data?.byProject.get(key) ?? 0),
    }
}
