import { useQuery } from "@tanstack/react-query"
import {
    discussionKeys,
    listItemDiscussionsOptions,
    removeItemDiscussionLinkOptions,
    restoreItemDiscussionOptions,
} from "../../../shared/api/hooks/discussions"
import { itemKeys } from "../../../shared/api/hooks/items"
import {
    setSubscriptionCommentsOptions,
    subscribeItemOptions,
    subscriptionKeys,
    takeOverSubscriptionOptions,
    unsubscribeItemOptions,
} from "../../../shared/api/hooks/subscriptions"
import { useAction } from "../../../shared/api/useAction"

/** The channels and threads an item is linked to or posts its changes in, and what changes them. */
export function useItemDiscussions(url: string) {
    const list = useQuery({ ...listItemDiscussionsOptions(url), retry: false })
    const own = [discussionKeys.itemPlaces(url)]
    // A place that comes or goes also changes the tab's count and what there is to choose, and a thread that is no
    // longer linked changes its channel.
    const places = [itemKeys.detail(url), subscriptionKeys.places(url), discussionKeys.all]
    const add = useAction(subscribeItemOptions(url), places)
    const stop = useAction(unsubscribeItemOptions(url), places)
    const unlink = useAction(removeItemDiscussionLinkOptions(url), places)
    const restore = useAction(restoreItemDiscussionOptions(url), places)
    const setComments = useAction(setSubscriptionCommentsOptions(url), own)
    const takeOver = useAction(takeOverSubscriptionOptions(url), own)
    const changes = [add, stop, unlink, restore, setComments, takeOver]
    return {
        list,
        add,
        stop,
        unlink,
        restore,
        setComments,
        takeOver,
        isPending: changes.some((one) => one.isPending),
        error: changes.find((one) => one.error)?.error ?? null,
    }
}

export type ItemDiscussionActions = ReturnType<typeof useItemDiscussions>
