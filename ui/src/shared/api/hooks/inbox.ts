import {
    InboxApi,
    type Place,
    type Quiet,
    type SetEntriesSeenInput,
    type SetLiveChangesInput,
    type SnoozeNotificationsInput,
} from "@kam/api"
import { infiniteQueryOptions, mutationOptions, queryOptions } from "@tanstack/react-query"
import { configuration } from "../client"

export const inboxApi = /* @__PURE__ */ new InboxApi(configuration)

// The workspace is in the keys although kam knows it from the session: signing in elsewhere starts new caches.
export const inboxKeys = {
    inbox: (workspace: string) => ["inbox", workspace] as const,
    notificationPreferences: (workspace: string) => ["notifications", workspace] as const,
    liveChanges: (workspace: string) => ["live-changes", workspace] as const,
    delivery: (workspace: string) => ["delivery", workspace] as const,
    channels: (workspace: string) => ["notification-channels", workspace] as const,
}

/** The inbox of every kind a page at a time from the newest, all of it or the unread entries only. */
export const inboxEntriesOptions = (workspace: string, unread: boolean) =>
    infiniteQueryOptions({
        queryKey: [...inboxKeys.inbox(workspace), "entries", unread ? "unread" : "all"] as const,
        queryFn: ({ signal, pageParam }) =>
            inboxApi.entries(
                { cursor: pageParam || undefined, unread: unread ? "1" : undefined },
                { signal },
            ),
        initialPageParam: "",
        getNextPageParam: (last) => last.next || undefined,
    })

/** How many entries of every kind are unread, also on pages not loaded. */
export const inboxUnreadOptions = (workspace: string) =>
    queryOptions({
        queryKey: [...inboxKeys.inbox(workspace), "unread-count"] as const,
        queryFn: async ({ signal }) => (await inboxApi.unread({ signal })).unread,
    })

/** Marks every unread entry read, also those on pages not loaded. */
export const readAllEntriesOptions = () =>
    mutationOptions({ mutationFn: () => inboxApi.readAllEntries() })

export const setEntriesSeenOptions = () =>
    mutationOptions({
        mutationFn: (body: SetEntriesSeenInput) => inboxApi.setEntriesSeen({ body }),
    })

export const notificationPreferencesOptions = (workspace: string) =>
    queryOptions({
        queryKey: inboxKeys.notificationPreferences(workspace),
        queryFn: ({ signal }) => inboxApi.notificationPreferences({ signal }),
    })

/** Saves what one place sends, or with no place resets it to the workspace's defaults (resetNotificationPlace). */
export const setNotificationPlaceOptions = () =>
    mutationOptions({
        mutationFn: ({ provider, place }: { provider: string; place: Place | null }) =>
            place
                ? inboxApi.setNotificationPlace({ provider, body: place })
                : inboxApi.resetNotificationPlace({ provider }),
    })

/** Saves one place's tab of the notification settings: its rules and its reminders, each only when given. */
export const savePlaceOptions = () =>
    mutationOptions({
        mutationFn: async (input: { provider: string; place?: Place; reminders?: boolean }) => {
            const { provider, place, reminders } = input
            if (place) await inboxApi.setNotificationPlace({ provider, body: place })
            if (reminders !== undefined)
                await inboxApi.setPlaceReminders({ provider, body: { reminders } })
        },
    })

/** Saves the quiet hours and the settings for open boards, each only when given. */
export const saveQuietOptions = () =>
    mutationOptions({
        mutationFn: async ({ quiet, live }: { quiet?: Quiet; live?: SetLiveChangesInput }) => {
            if (quiet) await inboxApi.setQuietHours({ body: quiet })
            if (live) await inboxApi.setLiveChanges({ body: live })
        },
    })

export const snoozeNotificationsOptions = () =>
    mutationOptions({
        mutationFn: (body: SnoozeNotificationsInput) => inboxApi.snoozeNotifications({ body }),
    })

export const liveChangesOptions = (workspace: string) =>
    queryOptions({
        queryKey: inboxKeys.liveChanges(workspace),
        queryFn: ({ signal }) => inboxApi.liveChanges({ signal }),
    })

export const myWorkOptions = (workspace: string) =>
    queryOptions({
        queryKey: ["my-work", workspace] as const,
        queryFn: async ({ signal }) => (await inboxApi.myWork({ signal })).items,
    })

import type { PushDeviceInput, SetDeliveryInput, SetPushInput } from "@kam/api"

/** The channels notifications go out on: what each can do, whether it is set up and on. */
export const channelsOptions = (workspace: string) =>
    queryOptions({
        queryKey: inboxKeys.channels(workspace),
        queryFn: async ({ signal }) => (await inboxApi.channels({ signal })).items,
    })

/** Whether web push is on in the workspace, and whether this person's browser gets it. */
export const getDeliveryOptions = (workspace: string) =>
    queryOptions({
        queryKey: inboxKeys.delivery(workspace),
        queryFn: ({ signal }) => inboxApi.getDelivery({ signal }),
    })

/** Turns a channel on or off in the workspace. */
export const setDeliveryOptions = () =>
    mutationOptions({ mutationFn: (body: SetDeliveryInput) => inboxApi.setDelivery({ body }) })

/** Sets web push up: its contact address, and its key the first time. */
export const setPushOptions = () =>
    mutationOptions({ mutationFn: (body: SetPushInput) => inboxApi.setPush({ body }) })

export const pushDeviceOptions = () =>
    mutationOptions({ mutationFn: (body: PushDeviceInput) => inboxApi.pushDevice({ body }) })

export const testPushOptions = () => mutationOptions({ mutationFn: () => inboxApi.testPush() })
