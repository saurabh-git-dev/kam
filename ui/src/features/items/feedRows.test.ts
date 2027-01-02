import { describe, expect, it } from "vitest"
import type { Entry } from "./components/ItemPanel/context"
import { feedRows } from "./feedRows"
import { threadsOf } from "./hooks/useItemPanelHistory"

const at = (minute: number) => new Date(Date.UTC(2026, 11, 20, 9, minute)).toISOString()
const entry = (id: number, field: string, minute: number, change: Partial<Entry> = {}) =>
    ({
        id,
        field,
        at: at(minute),
        actorId: "p1",
        name: "Ada",
        via: "",
        replyTo: null,
        ...change,
    }) as Entry

const log = [
    entry(1, "state", 0),
    entry(2, "priority", 4),
    entry(3, "label", 9),
    entry(4, "label", 12),
    entry(5, "state", 13, { actorId: "p2", name: "Ben" }),
    entry(6, "reaction", 14),
    entry(7, "code", 15),
    entry(8, "reminder", 16),
    entry(9, "cycle", 17, { via: "conversation:slack" }),
]
const threads = threadsOf([
    entry(20, "comment", 5),
    entry(21, "comment", 30, { via: "conversation:slack" }),
])
const keys = (filter: Parameters<typeof feedRows>[0]) =>
    feedRows(filter, { threads, log, events: [] }).map((row) =>
        row.kind === "change" ? row.entries.map((one) => one.id).join("+") : row.key,
    )

describe("The item's feed", () => {
    it("groups one person's changes within ten minutes, oldest first, and leaves out the noise", () => {
        expect(keys("Activity")).toEqual(["1+2", "thread-20", "3+4", "5", "7", "9", "thread-21"])
    })

    it("shows every entry of the history one by one under Events, with reactions and reminders", () => {
        expect(keys("Events")).toEqual(["1", "2", "3", "4", "5", "6", "7", "8", "9"])
    })

    it("leaves description edits out of Activity", () => {
        const edited = [...log, entry(10, "description", 20)]
        const rows = feedRows("Activity", { threads, log: edited, events: [] })
        expect(rows.some((row) => row.key === "change-10")).toBe(false)
        expect(feedRows("Events", { threads, log: edited, events: [] }).at(-1)?.key).toBe(
            "change-10",
        )
    })

    it("keeps back what is older than a page that is not read yet", () => {
        const rows = feedRows("Activity", { threads, log, events: [], since: at(13) })
        expect(rows.map((row) => row.key)).toEqual([
            "change-5",
            "change-7",
            "change-9",
            "thread-21",
        ])
    })

    it("leaves out a deleted comment under Activity, unless its replies need it", () => {
        const gone = (id: number, minute: number) => ({
            id,
            replyTo: null,
            createdAt: at(minute),
            deletedAt: at(minute + 1),
            author: "Ada",
            deletedBy: "Ada",
            fromPilot: false,
            mine: true,
        })
        const withGone = threadsOf(
            [entry(32, "comment", 8, { replyTo: 31 })],
            [gone(30, 6), gone(31, 7)],
        )
        const rows = feedRows("Activity", { threads: withGone, log: [], events: [] })
        expect(rows.map((row) => row.key)).toEqual(["thread-31"])
    })
})
