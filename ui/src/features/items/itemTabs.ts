import type { ItemTab } from "./components/ItemPanel/context"

const names = {
    Overview: "overview",
    Comments: "comments",
    Activities: "activities",
    Relations: "relations",
    Development: "development",
    Discussions: "discussions",
} as const satisfies Record<ItemTab, string>

/** The names that an address saved earlier may still have. */
const earlier: Record<string, ItemTab> = { subscriptions: "Discussions" }

export type ItemTabName = (typeof names)[ItemTab]

export const tabName = (tab: ItemTab): ItemTabName => names[tab]

export function tabInAddress(): ItemTab {
    const name = new URLSearchParams(location.search).get("tab") ?? ""
    const found = Object.entries(names).find(([, value]) => value === name)
    return found ? (found[0] as ItemTab) : (earlier[name] ?? "Overview")
}
