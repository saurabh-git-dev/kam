// The one feed of an item: its comment threads and its log in time order, oldest first, as a filter shows them.
import type { Entry } from "./components/ItemPanel/context"
import type { FeedFilter } from "./feedFilters"
import { isEntry, type Thread } from "./hooks/useItemPanelHistory"
import { netChanges } from "./netChanges"

type Event = { id: number; at: string }

export type FeedRow<E extends Event = Event> =
    | { kind: "thread"; key: string; at: string; thread: Thread }
    /** A change, or several by one person close together. */
    | { kind: "change"; key: string; at: string; entries: Entry[] }
    | { kind: "code"; key: string; at: string; event: E }

/** Shown only under Events: reactions, watching, reminders and snoozes. */
const noise = new Set([
    "reaction",
    "reminder",
    "snooze",
    "triage snooze",
    "watch",
    "watching",
    "subscribed",
])
/** Lines about comments, which the threads show themselves. */
const aboutComments = new Set(["comment", "comment edited", "comment deleted", "comment restored"])
/** Changes that stay a line of their own. */
const alone = new Set(["code", "description", "moved", "archive"])
const groupFor = 10 * 60_000

export function startedAt({ first, gone, replies: [reply] }: Thread) {
    if (first) return first.at
    if (gone) return gone.createdAt
    return isEntry(reply) ? reply.at : reply.createdAt
}

/** Under Activity, the comments show as cards, and description edits only under Events. */
function logFor(filter: FeedFilter, log: Entry[]) {
    if (filter === "Events") return log
    return log.filter(
        (h) => !noise.has(h.field) && !aboutComments.has(h.field) && h.field !== "description",
    )
}

/** Activity leaves out a deleted comment that has no replies to hold together; Events has its line. */
const threadsFor = (filter: FeedFilter, threads: Thread[]) =>
    filter === "Activity" ? threads.filter((t) => !t.gone || t.replies.length > 0) : []

type Row = FeedRow<Event>

const joins = (head: Entry, one: Entry) =>
    !alone.has(one.field) &&
    !alone.has(head.field) &&
    !one.via &&
    !head.via &&
    one.actorId === head.actorId &&
    Date.parse(one.at) - Date.parse(head.at) <= groupFor

/**
 * Changes one after the other by one person, within ten minutes of the first, become one line of what they did in
 * the end. A line whose changes undid each other is left out.
 */
function grouped<R extends Row>(rows: R[]) {
    const out: R[] = []
    for (const row of rows) {
        const last = out.at(-1)
        if (
            row.kind === "change" &&
            last?.kind === "change" &&
            joins(last.entries[0], row.entries[0])
        )
            out[out.length - 1] = {
                ...last,
                at: row.at,
                entries: [...last.entries, ...row.entries],
            }
        else out.push(row)
    }
    return out.flatMap((row) => {
        if (row.kind !== "change") return [row]
        const entries = netChanges(row.entries)
        return entries.length ? [{ ...row, entries }] : []
    })
}

const inTime = (a: Row, b: Row) =>
    Date.parse(a.at) - Date.parse(b.at) || a.key.localeCompare(b.key, "en", { numeric: true })

/**
 * `since`: while a page of the comments or the log is not read yet, what is older than both waits with it, so the
 * feed has no gap.
 */
export function feedRows<E extends Event>(
    filter: FeedFilter,
    {
        threads,
        log,
        events,
        since,
    }: { threads: Thread[]; log: Entry[]; events: E[]; since?: string },
): FeedRow<E>[] {
    const after = (at: string) => !since || Date.parse(at) >= Date.parse(since)
    const changes = logFor(filter, log).filter((h) => after(h.at))
    const rows: FeedRow<E>[] = [
        ...threadsFor(filter, threads)
            .filter((t) => after(startedAt(t)))
            .map((thread) => ({
                kind: "thread" as const,
                key: "thread-" + thread.id,
                at: startedAt(thread),
                thread,
            })),
        ...changes.map((one) => ({
            kind: "change" as const,
            key: "change-" + one.id,
            at: one.at,
            entries: [one],
        })),
        ...events
            .filter((event) => after(event.at))
            .map((event) => ({
                kind: "code" as const,
                key: "code-" + event.id,
                at: event.at,
                event,
            })),
    ]
    const sorted = rows.toSorted(inTime)
    return filter === "Activity" ? grouped(sorted) : sorted
}
