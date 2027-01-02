/** What the item's feed shows: everything but the noise, comments only, code, the chat service, or everything. */
export const feedFilters = ["Activity", "Comments", "Code", "Slack", "All"] as const
export type FeedFilter = (typeof feedFilters)[number]

/** The names in an address, the earlier tabs' too, so that a saved link still opens something near. */
const inAddress: Record<string, FeedFilter> = {
    activity: "Activity",
    comments: "Comments",
    code: "Code",
    slack: "Slack",
    all: "All",
    activities: "All",
    development: "Code",
    discussions: "Slack",
    subscriptions: "Slack",
}

export type FeedFilterName = Lowercase<FeedFilter>

export const filterName = (filter: FeedFilter) => filter.toLowerCase() as FeedFilterName

export function filterInAddress(): FeedFilter {
    return inAddress[new URLSearchParams(location.search).get("tab") ?? ""] ?? "Activity"
}

/** The comments show under every filter but Code. */
export const showsComments = (filter: FeedFilter) => filter !== "Code"
