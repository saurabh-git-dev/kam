import {
    RemindersApi,
    type PreviewInput,
    type ReminderChange,
    type ReminderInput,
    type SetInboxSeenInput,
    type SnoozeInputForEnum,
} from "@kam/api"
import { infiniteQueryOptions, mutationOptions, queryOptions } from "@tanstack/react-query"
import { configuration } from "../client"
import { inboxApi } from "./inbox"

export const remindersApi = /* @__PURE__ */ new RemindersApi(configuration)

export const reminderKeys = {
    all: (workspace: string) => ["reminders", workspace] as const,
    list: (workspace: string, removed: boolean) =>
        [...reminderKeys.all(workspace), removed ? "removed" : "active"] as const,
    runs: (workspace: string, reminder: string) =>
        [...reminderKeys.all(workspace), "runs", reminder] as const,
    channels: (workspace: string) => [...reminderKeys.all(workspace), "channels"] as const,
    inbox: (workspace: string) => ["reminder-inbox", workspace] as const,
}

/** The person's own reminders, or those deleted in the last 90 days. */
export const remindersOptions = (workspace: string, removed: boolean) =>
    queryOptions({
        queryKey: reminderKeys.list(workspace, removed),
        queryFn: ({ signal }) =>
            remindersApi.listReminders({ removed: removed ? "1" : undefined }, { signal }),
    })

export const reminderRunsOptions = (workspace: string, reminder: string) =>
    infiniteQueryOptions({
        queryKey: reminderKeys.runs(workspace, reminder),
        queryFn: ({ signal, pageParam }) =>
            remindersApi.reminderRuns({ reminder, cursor: pageParam || undefined }, { signal }),
        initialPageParam: "",
        getNextPageParam: (last) => last.next || undefined,
    })

/** The channels a reminder can go to besides the inbox, each saying whether it is one of the person's defaults. */
export const reminderChannelsOptions = (workspace: string) =>
    queryOptions({
        queryKey: reminderKeys.channels(workspace),
        queryFn: ({ signal }) => remindersApi.reminderChannels({ signal }),
    })

/** The schedule in words and its next dates, while it is being written. */
export const reminderPreviewOptions = (body: PreviewInput) =>
    queryOptions({
        queryKey: ["reminder-preview", body] as const,
        queryFn: ({ signal }) => remindersApi.previewReminder({ body }, { signal }),
        retry: false,
    })

export const addReminderOptions = () =>
    mutationOptions({ mutationFn: (body: ReminderInput) => remindersApi.addReminder({ body }) })

export const changeReminderOptions = () =>
    mutationOptions({
        mutationFn: ({ reminder, body }: { reminder: string; body: ReminderChange }) =>
            remindersApi.changeReminder({ reminder, body }),
    })

export const removeReminderOptions = () =>
    mutationOptions({ mutationFn: (reminder: string) => remindersApi.removeReminder({ reminder }) })

export const restoreReminderOptions = () =>
    mutationOptions({
        mutationFn: (reminder: string) => remindersApi.restoreReminder({ reminder }),
    })

export const runReminderOptions = () =>
    mutationOptions({ mutationFn: (reminder: string) => remindersApi.runReminder({ reminder }) })

/** A reminder's runs in the inbox, newest first; a snoozed one shows again at its new time. */
export const reminderInboxOptions = (workspace: string, unread: boolean) =>
    queryOptions({
        queryKey: [...reminderKeys.inbox(workspace), unread ? "unread" : "all"] as const,
        queryFn: ({ signal }) =>
            inboxApi.reminderInbox({ unread: unread ? "1" : undefined }, { signal }),
    })

export const setReminderSeenOptions = () =>
    mutationOptions({
        mutationFn: (body: SetInboxSeenInput) => inboxApi.setReminderSeen({ body }),
    })

export const readAllRemindersOptions = () =>
    mutationOptions({ mutationFn: () => inboxApi.readAllReminders() })

export const snoozeRunOptions = () =>
    mutationOptions({
        mutationFn: ({ run, until }: { run: number; until: SnoozeInputForEnum }) =>
            remindersApi.snoozeRun({ run: String(run), body: { _for: until } }),
    })
