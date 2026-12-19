// The inbox and each person's notification settings, on the generated client (ATL-225).
import {
    InboxApi,
    type Place,
    type Quiet,
    type SetInboxSeenInput,
    type SetLiveChangesInput,
    type SnoozeNotificationsInput,
} from "@kam/api"
import { mutationOptions, queryOptions } from "@tanstack/react-query"
import { configuration } from "../client"

export const inboxApi = /* @__PURE__ */ new InboxApi(configuration)

// The workspace is in the keys although kam knows it from the session: signing in elsewhere starts new caches.
export const inboxKeys = {
    inbox: (workspace: string) => ["inbox", workspace] as const,
    notificationPreferences: (workspace: string) => ["notifications", workspace] as const,
    liveChanges: (workspace: string) => ["live-changes", workspace] as const,
    reactionNotes: (workspace: string) => ["reaction-notes", workspace] as const,
    delivery: (workspace: string) => ["delivery", workspace] as const,
}

/** The notices of the inbox, newest first. */
export const inboxOptions = (workspace: string) =>
    queryOptions({
        queryKey: inboxKeys.inbox(workspace),
        queryFn: async ({ signal }) => (await inboxApi.inbox({}, { signal })).items,
    })

export const setInboxSeenOptions = () =>
    mutationOptions({ mutationFn: (body: SetInboxSeenInput) => inboxApi.setInboxSeen({ body }) })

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

export const setQuietHoursOptions = () =>
    mutationOptions({ mutationFn: (body: Quiet) => inboxApi.setQuietHours({ body }) })

export const snoozeNotificationsOptions = () =>
    mutationOptions({
        mutationFn: (body: SnoozeNotificationsInput) => inboxApi.snoozeNotifications({ body }),
    })

/** Changes on an open board and the chime, each person's own. */
export const liveChangesOptions = (workspace: string) =>
    queryOptions({
        queryKey: inboxKeys.liveChanges(workspace),
        queryFn: ({ signal }) => inboxApi.liveChanges({ signal }),
    })

export const setLiveChangesOptions = () =>
    mutationOptions({
        mutationFn: (body: SetLiveChangesInput) => inboxApi.setLiveChanges({ body }),
    })

/** Whether the inbox tells the person of reactions to their comments. */
export const reactionNotesOptions = (workspace: string) =>
    queryOptions({
        queryKey: inboxKeys.reactionNotes(workspace),
        queryFn: ({ signal }) => inboxApi.reactionNotes({ signal }),
    })

export const setReactionNotesOptions = () =>
    mutationOptions({
        mutationFn: (enabled: boolean) => inboxApi.setReactionNotes({ body: { enabled } }),
    })

/** The work items assigned to the person (My work). */
export const myWorkOptions = (workspace: string) =>
    queryOptions({
        queryKey: ["my-work", workspace] as const,
        queryFn: async ({ signal }) => (await inboxApi.myWork({ signal })).items,
    })

// Web push: the workspace's delivery settings and each person's browser (Integrations and Notifications).
import type { PushDeviceInput, SetDeliveryInput } from "@kam/api"

/** Whether web push is on in the workspace, and whether this person's browser gets it. */
export const getDeliveryOptions = (workspace: string) =>
    queryOptions({
        queryKey: inboxKeys.delivery(workspace),
        queryFn: ({ signal }) => inboxApi.getDelivery({ signal }),
    })

export const setDeliveryOptions = () =>
    mutationOptions({ mutationFn: (body: SetDeliveryInput) => inboxApi.setDelivery({ body }) })

/** Connects the person's browser to web push, or disconnects it. */
export const pushDeviceOptions = () =>
    mutationOptions({ mutationFn: (body: PushDeviceInput) => inboxApi.pushDevice({ body }) })

export const testPushOptions = () => mutationOptions({ mutationFn: () => inboxApi.testPush() })
