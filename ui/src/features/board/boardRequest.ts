/** What the board asks the server for. The server applies the filters, so they also find older closed work. */
export type BoardRequest = {
    search: string
    label: string
    assignee: string
    state: string
    cycle: string
    module: string
    priority: string
    mine: boolean
    older: Record<string, number>
    /** Calendar and Timeline load the dated work of the days they show instead. */
    range?: { from: string; to: string }
    planned: boolean
    unread?: boolean
    item?: string
}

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

export function olderLeft(left: Record<string, number> | undefined, states: string[]): number {
    return states.reduce((sum, id) => sum + (left?.[id] ?? 0), 0)
}

/** Asks for twice as much older work of a status, to come to one that lies deep in few steps. */
export const moreOlder = (older: Record<string, number>, state: string) => ({
    ...older,
    [state]: Math.max(olderPage, 2 * (older[state] ?? 0)),
})

export function showOlder(
    older: Record<string, number>,
    left: Record<string, number> | undefined,
    states: string[],
): Record<string, number> {
    const next = { ...older }
    for (const id of states) if (left?.[id]) next[id] = (next[id] ?? 0) + olderPage
    return next
}
