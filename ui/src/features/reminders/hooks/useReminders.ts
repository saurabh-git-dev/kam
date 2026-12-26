import type { Reminder } from "@kam/api"
import { useQuery } from "@tanstack/react-query"
import { useState } from "react"
import {
    changeReminderOptions,
    reminderKeys,
    remindersOptions,
    removeReminderOptions,
    restoreReminderOptions,
    runReminderOptions,
} from "../../../shared/api/hooks/reminders"
import { useAction } from "../../../shared/api/useAction"
import { confirm } from "../../../shared/lib/confirm"
import { blank, draftOf, type Draft } from "./useReminderForm"

export const tabs = ["Active", "Deleted"] as const
type Tab = (typeof tabs)[number]

/** The page's list, the reminder open in the dialog, and what a row can do. */
export function useReminders(workspace: string) {
    const [tab, setTab] = useState<Tab>("Active")
    const [dialog, setDialog] = useState<{ start: Draft; editing?: string } | null>(null)
    const list = useQuery(remindersOptions(workspace, tab === "Deleted"))
    const refresh = [reminderKeys.all(workspace)]
    const change = useAction(changeReminderOptions(), refresh)
    const remove = useAction(removeReminderOptions(), refresh)
    const restore = useAction(restoreReminderOptions(), refresh)
    const run = useAction(runReminderOptions(), refresh)
    return {
        tab,
        setTab,
        list,
        dialog,
        close: () => setDialog(null),
        create: (start: Partial<Draft> = {}) => setDialog({ start: blank(start) }),
        edit: (r: Reminder) => setDialog({ start: draftOf(r), editing: r.id }),
        // A place is set only where a reminder is asked for, so a copy goes to the person's own channels.
        duplicate: (r: Reminder) => setDialog({ start: { ...draftOf(r), places: {} } }),
        pause: (r: Reminder, paused: boolean) =>
            change.mutate({ reminder: r.id, body: { paused } }),
        onlyMe: (r: Reminder) =>
            confirm(
                {
                    title: `Send "${r.title}" to you directly?`,
                    about: `It stops posting in ${placeNames(r)}. A place can be set again only where the reminder is asked for.`,
                    action: "Send to me directly",
                },
                () => change.mutate({ reminder: r.id, body: { onlyMe: true } }),
            ),
        remove: (r: Reminder) =>
            confirm(
                {
                    title: `Delete "${r.title}"?`,
                    about: "It stops at once. You can restore it from Deleted for 90 days.",
                    action: "Delete",
                    danger: true,
                },
                () => remove.mutate(r.id),
            ),
        restore: (r: Reminder) => restore.mutate(r.id),
        run: (r: Reminder) => run.mutate(r.id),
        busy: change.isPending || remove.isPending || restore.isPending || run.isPending,
        error: change.error ?? remove.error ?? restore.error ?? run.error,
    }
}

export type Reminders = ReturnType<typeof useReminders>

/** The places a reminder is posted in, in words, such as #general. */
export const placeNames = (r: { places: Reminder["places"] }) =>
    Object.values(r.places)
        .map((one) => one.name)
        .join(", ")
