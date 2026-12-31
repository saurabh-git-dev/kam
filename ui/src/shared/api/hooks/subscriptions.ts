import { DiscussionsApi, type SubscribeItemInput } from "@kam/api"
import { mutationOptions, queryOptions } from "@tanstack/react-query"
import { configuration } from "../client"
import { itemAt, itemKeys } from "./items"

export const discussionsApi = /* @__PURE__ */ new DiscussionsApi(configuration)

// The places where a work item's changes are posted. url is the item's address, which names it in the keys.

export const subscriptionKeys = {
    /** Among the item's own keys, so it is read again with the item when something of it changes. */
    list: (url: string) => [...itemKeys.detail(url), "subscriptions"] as const,
    places: (url: string) => ["item-subscription-places", url] as const,
}

export const listItemSubscriptionsOptions = (url: string) =>
    queryOptions({
        queryKey: subscriptionKeys.list(url),
        queryFn: ({ signal }) => discussionsApi.listItemSubscriptions(itemAt(url), { signal }),
    })

/** The channels and linked threads to choose from. It asks the chat service, so read it when someone adds a place. */
export const listSubscriptionPlacesOptions = (url: string) =>
    queryOptions({
        queryKey: subscriptionKeys.places(url),
        queryFn: ({ signal }) => discussionsApi.listSubscriptionPlaces(itemAt(url), { signal }),
    })

export const subscribeItemOptions = (url: string) =>
    mutationOptions({
        mutationFn: (body: SubscribeItemInput) =>
            discussionsApi.subscribeItem({ ...itemAt(url), body }),
    })

export const unsubscribeItemOptions = (url: string) =>
    mutationOptions({
        mutationFn: (subscription: number) =>
            discussionsApi.unsubscribeItem({
                ...itemAt(url),
                subscription: String(subscription),
            }),
    })

export const setSubscriptionCommentsOptions = (url: string) =>
    mutationOptions({
        mutationFn: ({ subscription, comments }: { subscription: number; comments: boolean }) =>
            discussionsApi.setSubscriptionComments({
                ...itemAt(url),
                subscription: String(subscription),
                body: { comments },
            }),
    })

/** Posts the item's changes as the person who asks, when who turned them on may no longer edit the item. */
export const takeOverSubscriptionOptions = (url: string) =>
    mutationOptions({
        mutationFn: (subscription: number) =>
            discussionsApi.takeOverSubscription({
                ...itemAt(url),
                subscription: String(subscription),
            }),
    })
