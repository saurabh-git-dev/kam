import { useQuery } from "@tanstack/react-query"
import { liveChangesOptions } from "../shared/api/hooks/inbox"
import { projectChangeCountsOptions } from "../shared/api/hooks/projects"
import { reminderInboxOptions } from "../shared/api/hooks/reminders"
import { can, useMe } from "../shared/lib/me"

/**
 * How many notices in the inbox are unread, in all and by project, with the person's unread reminder runs in the
 * whole. One answer gives the projects' counts, so the whole and the projects always agree.
 */
export function useUnread(workspace: string) {
    const me = useMe().data
    const counts = useQuery({ ...projectChangeCountsOptions(workspace), refetchInterval: 60000 })
    // Someone who turned changes on the board off sees no numbers on the projects either.
    const board = useQuery({ ...liveChangesOptions(workspace), staleTime: Infinity })
    // The inbox's own unread list, so reading a run there changes the number at once.
    const reminders = useQuery({
        ...reminderInboxOptions(workspace, true),
        enabled: can(me, "reminders.read"),
        refetchInterval: 60000,
    })
    let unread = reminders.data?.items.length ?? 0
    for (const count of counts.data?.values() ?? []) unread += count
    return {
        unread,
        inProject: (key: string) =>
            board.data?.showOnBoard === false ? 0 : (counts.data?.get(key) ?? 0),
    }
}
