import { useQuery } from "@tanstack/react-query"
import { itemAt, itemKeys } from "../../../shared/api/hooks/items"
import { listItemThreadsOptions } from "../../../shared/api/hooks/slack"
import {
    listItemSubscriptionsOptions,
    setSubscriptionCommentsOptions,
    subscribeItemOptions,
    subscriptionKeys,
    takeOverSubscriptionOptions,
    unsubscribeItemOptions,
} from "../../../shared/api/hooks/subscriptions"
import { useAction } from "../../../shared/api/useAction"

/** The places where an item's changes are posted, and what changes them. */
export function useItemSubscriptions(url: string) {
    const list = useQuery(listItemSubscriptionsOptions(url))
    const own = [subscriptionKeys.list(url)]
    // Adding or removing a place also changes the tab's count, what there is to choose and a linked thread's updates.
    const places = [
        itemKeys.detail(url),
        subscriptionKeys.places(url),
        listItemThreadsOptions(url, itemAt(url)).queryKey,
    ]
    const add = useAction(subscribeItemOptions(url), places)
    const remove = useAction(unsubscribeItemOptions(url), places)
    const setComments = useAction(setSubscriptionCommentsOptions(url), own)
    const takeOver = useAction(takeOverSubscriptionOptions(url), own)
    return {
        list,
        add,
        remove,
        setComments,
        takeOver,
        isPending: remove.isPending || setComments.isPending || takeOver.isPending,
        error: remove.error ?? setComments.error ?? takeOver.error,
    }
}

export type ItemSubscriptionActions = ReturnType<typeof useItemSubscriptions>
