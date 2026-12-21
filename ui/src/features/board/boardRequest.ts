/** What the board asks the server for. The server applies the filters, so they also find older closed work (ATL-223). */
export type BoardRequest = {
    search: string
    label: string
    assignee: string
    state: string
    cycle: string
    module: string
    priority: string
    mine: boolean
    /** How many older closed items to load, by status. */
    older: Record<string, number>
    /** Calendar and Timeline load the dated work of the days they show instead. */
    range?: { from: string; to: string }
    /** Every item of cycles and modules, for their pages. */
    planned: boolean
    /** Also every item with unread notifications, whatever the filters. */
    unread?: boolean
    /** An item that is open in the panel but not loaded, by key or id. */
    item?: string
}

/** Older closed work comes this many items at a time. */
const olderPage = 50

export function boardQuery(request: BoardRequest): string {
    const params = new URLSearchParams()
    const put = (name: string, value: string) => {
        if (value) params.set(name, value)
    }
    put("search", request.search.trim())
    put("label", request.label)
    put("assignee", request.assignee)
    put("state", request.state)
    put("cycle", request.cycle)
    put("module", request.module)
    put("priority", request.priority)
    put("mine", request.mine ? "1" : "")
    if (request.range) {
        put("from", request.range.from)
        put("to", request.range.to)
    } else
        put(
            "older",
            Object.entries(request.older)
                .filter(([, count]) => count > 0)
                .toSorted(([a], [b]) => a.localeCompare(b))
                .map(([state, count]) => state + ":" + count)
                .join(","),
        )
    put("planned", request.planned ? "1" : "")
    put("unread", request.unread ? "1" : "")
    put("item", request.item ?? "")
    return params.toString()
}

/** How many older closed items of these statuses the server still has. */
export function olderLeft(left: Record<string, number> | undefined, states: string[]): number {
    return states.reduce((sum, id) => sum + (left?.[id] ?? 0), 0)
}

/** Asks for the next page of older work in these statuses. */
export function showOlder(
    older: Record<string, number>,
    left: Record<string, number> | undefined,
    states: string[],
): Record<string, number> {
    const next = { ...older }
    for (const id of states) if (left?.[id]) next[id] = (next[id] ?? 0) + olderPage
    return next
}
