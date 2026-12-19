import { dayAt, itemDays } from "../items/boardDisplay"
import type { Column, Dates, Item, State } from "../items/boardDisplay"
import { isClosed } from "../../shared/lib/dates"

// How wide a day is, and how many days stay free before the first item.
export const zooms = {
    week: { name: "Week", width: 44, before: 7 },
    month: { name: "Month", width: 16, before: 21 },
    quarter: { name: "Quarter", width: 5, before: 60 },
}
export type Zoom = keyof typeof zooms
const zoomKey = "kam.timeline.zoom"
export function savedZoom(): Zoom {
    try {
        const stored = localStorage.getItem(zoomKey) ?? ""
        if (Object.hasOwn(zooms, stored)) return stored as Zoom
    } catch {
        /* Storage can be blocked. */
    }
    return "month"
}
export function saveZoom(zoom: Zoom) {
    try {
        localStorage.setItem(zoomKey, zoom)
    } catch {
        /* Storage can be blocked. */
    }
}

export const ROW = 34
export type Row = { key: string; top: number; column: Column; item?: Item }
export type Part = "all" | "start" | "due"
export const sameDays = (a: Dates, b: Dates) => {
    const [one, two] = [itemDays(a), itemDays(b)]
    return one?.from === two?.from && one?.to === two?.to
}

/** The first day of each month or year from the one the first day is in. */
export function starts(first: number, last: number, every: "month" | "year") {
    const days: number[] = []
    const [year, month] = dayAt(first).split("-").map(Number)
    for (let i = 0; ; i++) {
        const at = every === "year" ? Date.UTC(year + i, 0, 1) : Date.UTC(year, month - 1 + i, 1)
        const day = at / 86_400_000
        if (day > last) return days
        days.push(day)
    }
}

/** A row per item, under a row per group when grouped. Items without dates only when they are shown. */
export function timelineRows(columns: Column[], grouped: boolean, undatedShown: boolean) {
    const rows: Row[] = []
    let height = 0
    for (const column of columns) {
        const shown = column.items.filter((item) => undatedShown || itemDays(item))
        if (!shown.length) continue
        for (const item of [...(grouped ? [undefined] : []), ...shown]) {
            rows.push({ key: column.id + "/" + (item?.id ?? ""), top: height, column, item })
            height += ROW
        }
    }
    return { rows, height }
}

/**
 * Arrows go from open work to what waits for it. An item can be in several groups, so the nearest rows are joined.
 * Early holds the items that start before a blocker is due, with the keys of those blockers.
 */
export function timelineLinks({
    rows,
    datesOf,
    states,
    projectKey,
    x,
}: {
    rows: Row[]
    datesOf: (item: Item) => Dates
    states: State[]
    projectKey: string
    x: (day: number) => number
}) {
    const rowsOf = new Map<string, Row[]>()
    for (const row of rows)
        if (row.item) rowsOf.set(row.item.id, [...(rowsOf.get(row.item.id) ?? []), row])
    const early = new Map<string, Set<string>>()
    const links = rows.flatMap((row) => {
        const { item } = row
        const days = item && itemDays(datesOf(item))
        if (!days) return []
        const closed = isClosed(states.find((state) => state.id === item.stateId)?.stateGroup)
        return (item.blockerIds ?? []).flatMap((id) => {
            const away = (one: Row) => Math.abs(one.top - row.top)
            const [from] = (rowsOf.get(id) ?? []).toSorted((a, b) => away(a) - away(b))
            const blocker = from?.item && datesOf(from.item)
            const until = blocker && itemDays(blocker)
            if (!until) return []
            const soon = !closed && !!blocker.dueDate && days.from < until.to
            if (soon)
                early.set(
                    item.id,
                    (early.get(item.id) ?? new Set()).add(projectKey + "-" + from.item!.number),
                )
            const [x1, y1] = [x(until.to + 1), from.top + ROW / 2]
            const [x2, y2] = [x(days.from) - 1, row.top + ROW / 2]
            // Back to an earlier day, the line runs between the rows.
            const between = y2 - (Math.sign(y2 - y1) * ROW) / 2
            const line =
                x2 - x1 >= 18
                    ? `M${x1} ${y1}H${x2 - 10}V${y2}H${x2}`
                    : `M${x1} ${y1}h8V${between}H${x2 - 10}V${y2}H${x2}`
            return [
                {
                    key: row.key + id,
                    soon,
                    line,
                    head: `M${x2 - 5} ${y2 - 4}L${x2} ${y2}L${x2 - 5} ${y2 + 4}`,
                },
            ]
        })
    })
    return { early, links }
}
