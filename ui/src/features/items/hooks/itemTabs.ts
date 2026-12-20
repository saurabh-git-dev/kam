import type { ItemTab } from "../components/ItemPanel/context"

/** How each tab of the item panel is named in the address, as in ?item=ATL-12&tab=comments. */
const names = {
    Overview: "overview",
    Comments: "comments",
    Activities: "activities",
    Relations: "relations",
    "Development and Slack": "development",
} as const satisfies Record<ItemTab, string>

export type ItemTabName = (typeof names)[ItemTab]

export const tabName = (tab: ItemTab): ItemTabName => names[tab]

/** The tab the address names; the Overview when it names none or one that does not exist. */
export function tabInAddress(): ItemTab {
    const name = new URLSearchParams(location.search).get("tab")
    const found = Object.entries(names).find(([, value]) => value === name)
    return found ? (found[0] as ItemTab) : "Overview"
}
