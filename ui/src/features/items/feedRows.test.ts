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

    it("shows reactions, reminders and every change one by one under All", () => {
        expect(keys("All")).toEqual([
            "1",
            "2",
            "thread-20",
            "3",
            "4",
            "5",
            "6",
            "7",
            "8",
            "9",
            "thread-21",
        ])
    })

    it("has only comments, only code, or only what came from a chat service", () => {
        expect(keys("Comments")).toEqual(["thread-20", "thread-21"])
        expect(keys("Code")).toEqual(["7"])
        expect(keys("Slack")).toEqual(["9", "thread-21"])
    })

    it("keeps back what is older than a page that is not read yet", () => {
        const rows = feedRows("All", { threads, log, events: [], since: at(13) })
        expect(rows.map((row) => row.key)).toEqual([
            "change-5",
            "change-6",
            "change-7",
            "change-8",
            "change-9",
            "thread-21",
        ])
    })
})
