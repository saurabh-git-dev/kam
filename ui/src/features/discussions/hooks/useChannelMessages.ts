import { useInfiniteQuery } from "@tanstack/react-query"
import { listDiscussionMessagesOptions } from "../../../shared/api/hooks/discussions"
import { rereadEvery } from "./useDiscussions"

/** The threads of a channel, oldest first, with the earlier pages loaded on demand. Read again on focus and in time. */
export function useChannelMessages(channel: string, enabled: boolean) {
    const pages = useInfiniteQuery({
        ...listDiscussionMessagesOptions(channel),
        enabled,
        refetchOnWindowFocus: true,
        refetchInterval: rereadEvery,
    })
    return {
        pages,
        threads: pages.data?.pages.toReversed().flatMap((page) => page.items) ?? [],
    }
}
