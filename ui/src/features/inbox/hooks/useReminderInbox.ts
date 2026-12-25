import type { ReminderEntriesRow } from "@kam/api"
import { useQuery } from "@tanstack/react-query"
import {
    readAllRemindersOptions,
    reminderInboxOptions,
    reminderKeys,
    setReminderSeenOptions,
    snoozeRunOptions,
} from "../../../shared/api/hooks/reminders"
import { useAction } from "../../../shared/api/useAction"
import { can, useMe } from "../../../shared/lib/me"

export type ReminderEntry = ReminderEntriesRow

/** When an entry shows in the inbox: when it was sent, or the end of its snooze. */
export const shownAt = (entry: ReminderEntry) => entry.shownAt ?? entry.createdAt

/** The person's reminder runs in the inbox, with the same filter and search as the rest of it. */
export function useReminderInbox(workspace: string, unread: boolean, query: string) {
    const me = useMe().data
    const refresh = [reminderKeys.inbox(workspace)]
    const entries = useQuery({
        ...reminderInboxOptions(workspace, unread),
        enabled: can(me, "reminders.read"),
        refetchInterval: 15000,
    })
    const seen = useAction(setReminderSeenOptions(), refresh)
    const readAll = useAction(readAllRemindersOptions(), refresh)
    const snooze = useAction(snoozeRunOptions(), refresh)
    const words = query.trim().toLowerCase()
    const visible = (entries.data?.items ?? []).filter((one) =>
        [one.title, one.body].join(" ").toLowerCase().includes(words),
    )
    return {
        entries,
        visible,
        unread: visible.filter((one) => !one.seen).length,
        seen,
        readAll,
        snooze,
        error: seen.error ?? readAll.error ?? snooze.error,
    }
}

export type ReminderInbox = ReturnType<typeof useReminderInbox>
