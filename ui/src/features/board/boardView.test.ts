import { describe, expect, it } from "vitest"
import { readDisplay, type Item } from "../items/boardDisplay"
import type { BoardRequest } from "./boardRequest"
import type { Board } from "./hooks/useBoardData"
import { emptyBoard } from "./hooks/useBoardPage"
import { boardView } from "./boardView"

const item = (number: number, part: Partial<Item> = {}): Item => ({
    id: "i" + number,
    number,
    title: "Item " + number,
    parentId: null,
    snoozedUntil: null,
    priority: "none",
    assignedToMe: false,
    moduleId: null,
    cycleId: null,
    stateId: "todo",
    startDate: "",
    dueDate: "",
    createdAt: "",
    updatedAt: "",
    archivedAt: null,
    assigneeIds: [],
    labelIds: [],
    ...part,
})

const data = {
    ...emptyBoard,
    states: [
        { id: "todo", name: "Todo", stateGroup: "unstarted" },
        { id: "done", name: "Done", stateGroup: "completed" },
        { id: "gone", name: "Cancelled", stateGroup: "cancelled" },
    ],
    labels: [{ id: "bug", name: "Bug", color: "#f00" }],
    items: [
        item(1, { labelIds: ["bug"] }),
        item(2, { stateId: "done", assignedToMe: true }),
        item(3, { stateId: "gone" }),
        item(4, { archivedAt: "2026-01-01" }),
        item(5, { snoozedUntil: "2999-01-01T00:00:00Z" }),
    ],
} as unknown as Board

const request: BoardRequest = {
    search: "",
    label: "",
    assignee: "",
    state: "",
    cycle: "",
    module: "",
    priority: "",
    mine: false,
    older: {},
    planned: false,
}

const view = (display: object = {}, more: Partial<Parameters<typeof boardView>[0]> = {}) =>
    boardView({
        data,
        display: readDisplay(JSON.stringify(display)),
        request,
        projectKey: "ATL",
        search: "",
        onlyMine: false,
        priority: "",
        now: Date.parse("2026-12-16"),
        ...more,
    })
const numbers = (shown: ReturnType<typeof view>) => shown.visibleItems.map((one) => one.number)

describe("boardView", () => {
    it("leaves out archived, snoozed and cancelled work, and counts the cancelled", () => {
        const shown = view()
        expect(numbers(shown)).toEqual([1, 2])
        expect(shown.hiddenCancelled).toBe(1)
        expect(numbers(view({ showCancelled: true }))).toEqual([1, 2, 3])
        expect(numbers(view({ snooze: "snoozed" }))).toEqual([5])
    })

    it("shows the unread items whatever the view hides, in a column for every status", () => {
        const display = {
            label: "bug",
            group: "state",
            columns: [{ id: "a", name: "A", states: ["todo"] }],
        }
        const shown = view(display, { search: "nothing", only: new Set(["i3", "i4", "i5"]) })
        expect(numbers(shown)).toEqual([3, 4, 5])
        expect(shown.columns.flatMap((column) => column.items)).toHaveLength(3)
    })

    it("filters by label, status and mine, and searches the key and the title", () => {
        expect(numbers(view({ label: "bug" }))).toEqual([1])
        expect(numbers(view({ state: "gone" }))).toEqual([3])
        expect(numbers(view({}, { onlyMine: true }))).toEqual([2])
        expect(numbers(view({}, { search: "atl-2" }))).toEqual([2])
    })

    it("forgets a filter on a label that is gone", () => {
        const shown = view({ label: "removed" })
        expect(shown.labelFilters).toEqual([])
        expect(numbers(shown)).toEqual([1, 2])
    })

    it("shows items with any of several labels or people, or without any", () => {
        expect(numbers(view({ labels: ["bug", "none"] }))).toEqual([1, 2])
        expect(numbers(view({ labels: ["none"] }))).toEqual([2])
        expect(numbers(view({ assignees: ["none"] }))).toEqual([1, 2])
    })

    it("reads the one label or person an older view kept", () => {
        const shown = readDisplay(JSON.stringify({ label: "bug", assignee: "p1" }))
        expect(shown.labels).toEqual(["bug"])
        expect(shown.assignees).toEqual(["p1"])
    })

    it("groups the shown items by status", () => {
        const columns = view().columns.map((column) => [column.name, column.items.length])
        expect(columns).toEqual([
            ["Todo", 1],
            ["Done", 1],
        ])
    })

    it("says whether the server was asked for filtered work", () => {
        expect(view().filtered).toBe(false)
        expect(view({}, { request: { ...request, mine: true } }).filtered).toBe(true)
    })
})
