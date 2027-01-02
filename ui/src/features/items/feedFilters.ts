/**
 * What the item's feed shows. Activity: the comments and the changes that matter, as one-line events. Events: every
 * entry of the history, one line each.
 */
export const feedFilters = ["Activity", "Events"] as const
export type FeedFilter = (typeof feedFilters)[number]

/** The names in an address, the earlier tabs' too, so that a saved link still opens something near. */
const inAddress: Record<string, FeedFilter> = {
    activity: "Activity",
    events: "Events",
    all: "Events",
    activities: "Events",
}

export type FeedFilterName = Lowercase<FeedFilter>

export const filterName = (filter: FeedFilter) => filter.toLowerCase() as FeedFilterName

export function filterInAddress(): FeedFilter {
    return inAddress[new URLSearchParams(location.search).get("tab") ?? ""] ?? "Activity"
}

/** The comments show as cards, with their replies, under Activity; Events has a line for each. */
export const showsComments = (filter: FeedFilter) => filter === "Activity"
