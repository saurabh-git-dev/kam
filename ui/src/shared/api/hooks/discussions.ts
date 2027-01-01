import type { AddChannelInput, RestorePlaceInput, SyncInput } from "@kam/api"
import { infiniteQueryOptions, mutationOptions, queryOptions } from "@tanstack/react-query"
import { itemAt, itemKeys } from "./items"
import { discussionsApi } from "./subscriptions"

// The channels of the chat services that kam knows of, with the messages and members kam keeps of them. A channel is
// read by its members only, so every key is under the one root that is read again when membership changes.

const root = "discussions"

export const discussionKeys = {
    all: [root] as const,
    channels: () => [root, "channels"] as const,
    channel: (id: string) => [root, "channel", id] as const,
    messages: (id: string) => [root, "channel", id, "messages"] as const,
    thread: (id: string, thread: string) => [root, "channel", id, "thread", thread] as const,
    members: (id: string) => [root, "channel", id, "members"] as const,
    places: () => [root, "places"] as const,
    /** Among the item's own keys, so it is read again with the item when something of it changes. */
    links: (url: string) => [...itemKeys.detail(url), "discussion-links"] as const,
    /** Among the item's own keys, so it is read again with the item when something of it changes. */
    itemPlaces: (url: string) => [...itemKeys.detail(url), "discussions"] as const,
}

export const listDiscussionChannelsOptions = () =>
    queryOptions({
        queryKey: discussionKeys.channels(),
        queryFn: ({ signal }) => discussionsApi.listDiscussionChannels({ signal }),
    })

export const showDiscussionChannelOptions = (channel: string) =>
    queryOptions({
        queryKey: discussionKeys.channel(channel),
        queryFn: ({ signal }) => discussionsApi.showDiscussionChannel({ channel }, { signal }),
    })

/** The channel's threads a page at a time, from the newest page to the earlier ones. A page has its oldest first. */
export const listDiscussionMessagesOptions = (channel: string) =>
    infiniteQueryOptions({
        queryKey: discussionKeys.messages(channel),
        queryFn: ({ signal, pageParam }) =>
            discussionsApi.listDiscussionMessages(
                { channel, cursor: pageParam || undefined },
                { signal },
            ),
        initialPageParam: "",
        getNextPageParam: (last) => last.next || undefined,
    })

/** One thread with every message of it. */
export const showDiscussionThreadOptions = (channel: string, thread: string) =>
    queryOptions({
        queryKey: discussionKeys.thread(channel, thread),
        queryFn: ({ signal }) =>
            discussionsApi.showDiscussionThread({ channel, thread }, { signal }),
    })

export const listDiscussionMembersOptions = (channel: string) =>
    queryOptions({
        queryKey: discussionKeys.members(channel),
        queryFn: async ({ signal }) =>
            (await discussionsApi.listDiscussionMembers({ channel }, { signal })).items,
    })

/** The channels a chat service can reach that kam does not have. It asks the service, so read it when one is added. */
export const listDiscussionPlacesOptions = () =>
    queryOptions({
        queryKey: discussionKeys.places(),
        queryFn: async ({ signal }) =>
            (await discussionsApi.listDiscussionPlaces({ signal })).items,
    })

export const addDiscussionChannelOptions = () =>
    mutationOptions({
        mutationFn: (body: AddChannelInput) => discussionsApi.addDiscussionChannel({ body }),
    })

export const setDiscussionSyncOptions = (channel: string) =>
    mutationOptions({
        mutationFn: (body: SyncInput) => discussionsApi.setDiscussionSync({ channel, body }),
    })

export const archiveDiscussionChannelOptions = (channel: string) =>
    mutationOptions({
        mutationFn: () => discussionsApi.archiveDiscussionChannel({ channel }),
    })

export const addDiscussionMemberOptions = (channel: string) =>
    mutationOptions({
        mutationFn: (personId: string) =>
            discussionsApi.addDiscussionMember({ channel, body: { personId } }),
    })

export const removeDiscussionMemberOptions = (channel: string) =>
    mutationOptions({
        mutationFn: (member: number) =>
            discussionsApi.removeDiscussionMember({ channel, member: String(member) }),
    })

// What of the chat services is linked to a work item. url is the item's address, which names it in the keys.

/** The channels and threads that the item is linked to or posts its changes in, for its Discussions tab. */
export const listItemDiscussionsOptions = (url: string) =>
    queryOptions({
        queryKey: discussionKeys.itemPlaces(url),
        queryFn: ({ signal }) => discussionsApi.listItemDiscussions(itemAt(url), { signal }),
    })

export const listItemDiscussionLinksOptions = (url: string) =>
    queryOptions({
        queryKey: discussionKeys.links(url),
        queryFn: async ({ signal }) =>
            (await discussionsApi.listItemDiscussionLinks(itemAt(url), { signal })).items,
    })

/** Brings back the archived channel of a place of the item, with its sync off. */
export const restoreItemDiscussionOptions = (url: string) =>
    mutationOptions({
        mutationFn: (body: RestorePlaceInput) =>
            discussionsApi.restoreItemDiscussion({ ...itemAt(url), body }),
    })

export const removeItemDiscussionLinkOptions = (url: string) =>
    mutationOptions({
        mutationFn: (link: number) =>
            discussionsApi.removeItemDiscussionLink({ ...itemAt(url), link: String(link) }),
    })
