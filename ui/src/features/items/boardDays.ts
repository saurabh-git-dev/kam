import type { Item } from "./boardDisplay"

export type Dates = Pick<Item, "startDate" | "dueDate">

// Days are counted in UTC, where each has 24 hours, so a time zone or summer time never moves one.
const DAY = 86_400_000
export const dayNumber = (day: string) => Date.parse(day + "T00:00:00Z") / DAY
export const dayAt = (number: number) => new Date(number * DAY).toISOString().slice(0, 10)
/** The first and last day an item takes. With one date only, that is one day. */
export function itemDays({ startDate, dueDate }: Dates) {
    const from = startDate || dueDate,
        to = dueDate || startDate
    return from ? { from: dayNumber(from), to: dayNumber(to) } : null
}
// The days that the server accepts.
const firstDay = dayNumber("2000-01-01"),
    lastDay = dayNumber("2199-12-31")
/** Moves an item by some days, or only its first or last day. A moved item gets no date that it did not have. */
export function changeDays(
    { startDate, dueDate }: Dates,
    by: number,
    part: "all" | "start" | "due" = "all",
): Dates {
    const days = itemDays({ startDate, dueDate })
    if (!days || !by) return { startDate, dueDate }
    if (part === "start")
        return {
            startDate: dayAt(Math.max(firstDay, Math.min(days.from + by, days.to))),
            dueDate: dayAt(days.to),
        }
    if (part === "due")
        return {
            startDate: dayAt(days.from),
            dueDate: dayAt(Math.min(lastDay, Math.max(days.to + by, days.from))),
        }
    const moved = Math.max(firstDay - days.from, Math.min(lastDay - days.to, by))
    return {
        startDate: startDate && dayAt(days.from + moved),
        dueDate: dueDate && dayAt(days.to + moved),
    }
}
