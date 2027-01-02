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

const set = (oldValue: string, newValue: string) => ({ oldValue, newValue })
const log = [
    entry(1, "state", 0, set("Todo", "Doing")),
    entry(2, "priority", 4, set("none", "high")),
    entry(3, "label", 9, set("", "Bug")),
    entry(4, "label", 12, set("", "Auth")),
    entry(5, "state", 13, { actorId: "p2", name: "Ben", ...set("Doing", "Review") }),
    entry(6, "reaction", 14),
    entry(7, "code", 15),
    entry(8, "reminder", 16),
    entry(9, "cycle", 17, { via: "conversation:slack", ...set("", "Sprint 4") }),
]
const threads = threadsOf([
    entry(20, "comment", 5),
    entry(21, "comment", 30, { via: "conversation:slack" }),
])
const keys = (filter: Parameters<typeof feedRows>[0]) =>
    feedRows(filter, { threads, log, events: [] }).map((row) =>
        row.kind === "change" ? row.entries.map((one) => one.id).join("+") : row.key,
    )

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
        const withGone = threadsOf(
            [entry(32, "comment", 8, { replyTo: 31 })],
            [gone(30, 6), gone(31, 7)],
        )
        const rows = feedRows("Activity", { threads: withGone, log: [], events: [] })
        expect(rows.map((row) => row.key)).toEqual(["thread-31"])
    })
})

const assign = (id: number, minute: number, name: string) =>
    entry(id, "assignee", minute, { ...set("", name), oldPerson: "", newPerson: name })
const unassign = (id: number, minute: number, name: string) =>
    entry(id, "assignee", minute, { ...set(name, ""), oldPerson: name, newPerson: "" })
const lines = (changes: Entry[]) =>
    feedRows("Activity", { threads: [], log: changes, events: [] }).map((row) =>
        row.kind === "change"
            ? row.entries.map((one) => one.field + ":" + one.oldValue + ">" + one.newValue)
            : [row.key],
    )

describe("A line of one person's changes under Activity", () => {
    it("ends ten minutes after its first change, however close the next one is", () => {
        const changes = [
            entry(1, "priority", 0, set("none", "low")),
            entry(2, "priority", 6, set("low", "high")),
            entry(3, "label", 11, set("", "Bug")),
        ]
        expect(lines(changes)).toEqual([["priority:none>low", "priority:low>high"], ["label:>Bug"]])
    })

    it("leaves out whom it assigned and took off again, and names each person once", () => {
        const changes = [
            assign(1, 0, "Kai"),
            assign(2, 1, "Nora"),
            unassign(3, 2, "Kai"),
            assign(4, 3, "Kai"),
            unassign(5, 4, "Nora"),
            unassign(6, 5, "Sam"),
        ]
        expect(lines(changes)).toEqual([["assignee:>Kai", "assignee:Sam>"]])
    })

    it("leaves out a status that was put back where it was", () => {
        const changes = [
            entry(1, "state", 0, set("Todo", "Doing")),
            entry(2, "state", 1, set("Doing", "Todo")),
            entry(3, "label", 2, set("", "Bug")),
        ]
        expect(lines(changes)).toEqual([["label:>Bug"]])
    })

    it("is left out when its changes undid each other", () => {
        const changes = [
            assign(1, 0, "Kai"),
            entry(2, "priority", 1, set("none", "high")),
            unassign(3, 2, "Kai"),
            entry(4, "priority", 3, set("high", "none")),
            entry(5, "title", 4, set("Old", "New")),
            entry(6, "title", 5, set("New", "Old")),
        ]
        expect(lines(changes)).toEqual([])
        expect(feedRows("Events", { threads: [], log: changes, events: [] })).toHaveLength(6)
    })
})
