import type {
    ChannelDetails,
    ChannelsAnswer,
    DiscussionsChannel,
    Member,
    Message,
    DiscussionsPlace as Place,
    Thread,
} from "@kam/api"
import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import {
    createMemoryHistory,
    createRootRoute,
    createRouter,
    RouterProvider,
} from "@tanstack/react-router"
import { render } from "@testing-library/react"
import type { ReactNode } from "react"
import { vi } from "vitest"
import { authKeys } from "../../../../shared/api/hooks/auth"
import { markedAccountsOptions } from "../../../../shared/api/hooks/settings"
import { discussionsApi } from "../../../../shared/api/hooks/subscriptions"
import { meOf } from "../../../settings/testing"

export const channelOf = (change: Partial<DiscussionsChannel> = {}): DiscussionsChannel => ({
    id: "c1",
    source: "slack",
    name: "planning",
    sync: "channel",
    archived: false,
    unreachable: false,
    importing: false,
    member: true,
    ...change,
})

export const detailsOf = (change: Partial<ChannelDetails> = {}): ChannelDetails => ({
    ...channelOf(),
    keepDays: null,
    keepFiles: true,
    importDays: 0,
    importWaitsUntil: null,
    oldestAt: null,
    unreachableAt: null,
    archivedAt: null,
    membersSyncedAt: "2026-12-20T10:00:00Z",
    membersStale: false,
    connected: true,
    members: 3,
    messages: 12,
    syncedThreads: 0,
    subscribedItems: 0,
    linkedItems: 0,
    url: "https://app.slack.com/archives/C1",
    ...change,
})

export const messageOf = (key: string, text: string, change: Partial<Message> = {}): Message => ({
    key,
    text,
    author: { name: "Asha Rao", kind: "person", personId: "p2" },
    sentAt: "2026-12-20T10:00:00Z",
    editedAt: null,
    aboutItem: false,
    item: null,
    files: [],
    url: "",
    ...change,
})

export const memberOf = (change: Partial<Member> = {}): Member => ({
    name: "Asha Rao",
    kind: "person",
    personId: "p2",
    fromProvider: true,
    addedId: null,
    addedBy: "",
    addedAt: null,
    ...change,
})

/** Answers the page's reads: the list, the open channel and its threads. */
export function answers({
    channels = [channelOf()],
    details = detailsOf(),
    threads = [] as Thread[],
    connected = true,
    accountLinked = true,
    places = [] as Place[],
} = {}) {
    const list: ChannelsAnswer = {
        providers: [{ kind: "slack", name: "Slack", connected }],
        accountLinked,
        channels,
    }
    vi.spyOn(discussionsApi, "listDiscussionChannels").mockResolvedValue(list)
    vi.spyOn(discussionsApi, "showDiscussionChannel").mockResolvedValue(details)
    vi.spyOn(discussionsApi, "listDiscussionPlaces").mockResolvedValue({ items: places, next: "" })
    return vi
        .spyOn(discussionsApi, "listDiscussionMessages")
        .mockResolvedValue({ items: threads, next: "" })
}

/** Shows a part as the person with these permissions, at the channel the address names. */
export function show(ui: ReactNode, permissions: string[] = [], channel = "") {
    history.replaceState(null, "", "/discussions" + (channel && "?channel=" + channel))
    const client = new QueryClient({
        defaultOptions: { queries: { retry: false, staleTime: Infinity } },
    })
    client.setQueryData(authKeys.me(), meOf(permissions))
    client.setQueryData(markedAccountsOptions().queryKey, [])
    const router = createRouter({
        routeTree: createRootRoute({ component: () => ui }),
        history: createMemoryHistory(),
    })
    return render(
        <QueryClientProvider client={client}>
            <RouterProvider router={router} />
        </QueryClientProvider>,
    )
}
