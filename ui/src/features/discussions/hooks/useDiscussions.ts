import type { ChannelDetails, DiscussionsChannel as Channel } from "@kam/api"
import { useQuery } from "@tanstack/react-query"
import {
    listDiscussionChannelsOptions,
    listDiscussionPlacesOptions,
    showDiscussionChannelOptions,
} from "../../../shared/api/hooks/discussions"
import { can, useMe } from "../../../shared/lib/me"

/** How often what is open is read again: there is no live stream. */
export const rereadEvery = 60_000

export const channelPath = (id: string) => "/discussions?channel=" + encodeURIComponent(id)

/** What is kept of a channel, as its header and the list's groups name it. */
export const keptText = (channel: Pick<Channel, "sync" | "archived">) =>
    channel.archived
        ? "Archived"
        : { channel: "Whole channel", thread: "Linked threads", off: "Not kept" }[channel.sync]

/** The channel that opens when the address names none: one kept whole that the person reads, else any they read. */
function firstChannel(channels: Channel[]) {
    const mine = channels.filter((one) => one.member)
    return (mine.find((one) => one.sync === "channel" && !one.archived) ?? mine[0])?.id
}

/** The channels the person may see, the one in the address, and what they may do. */
export function useDiscussions() {
    const me = useMe().data
    const list = useQuery({
        ...listDiscussionChannelsOptions(),
        refetchOnWindowFocus: true,
        refetchInterval: rereadEvery,
    })
    const channels = list.data?.channels ?? []
    const id = new URLSearchParams(location.search).get("channel") ?? firstChannel(channels)
    const channel = useQuery({
        ...showDiscussionChannelOptions(id!),
        enabled: !!id,
        refetchOnWindowFocus: true,
        refetchInterval: rereadEvery,
    })
    return {
        me,
        list,
        channels,
        id,
        channel,
        manages: can(me, "discussions.manage"),
        connected: (list.data?.providers ?? []).filter((one) => one.connected),
    }
}

/**
 * Whether an archived channel can come back now, for someone who manages discussions: its chat service is connected
 * to the workspace it was in and reaches it again. The service is asked only for an archived channel.
 */
export function useComesBack(channel: ChannelDetails, manages: boolean) {
    const places = useQuery({
        ...listDiscussionPlacesOptions(),
        enabled: manages && channel.archived && channel.connected,
    })
    return !!places.data?.some((place) => place.archivedId === channel.id)
}

export type DiscussionsPage = ReturnType<typeof useDiscussions>
