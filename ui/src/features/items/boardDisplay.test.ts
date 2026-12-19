import { describe, expect, it } from "vitest"
import { changeDays, groupItems, readDisplay, sortItems, type Item } from "./boardDisplay"

const item = (change: Partial<Item>) => ({ ...change }) as Item

describe("A stored display", () => {
    it("falls back to the usual arrangement for what an older version wrote", () => {
        const display = readDisplay('{"group":"colour","sort":"due","hidden":["labels","x"]}')
        expect(display).toMatchObject({ group: "state", sort: "due", hidden: ["labels"] })
        expect(readDisplay("not json").group).toBe("state")
    })
})

describe("Grouping and sorting items", () => {
    it("puts items without a label in a column of their own", () => {
        const items = [item({ id: "a", labelIds: ["bug"] }), item({ id: "b", labelIds: [] })]
        const columns = groupItems(items, "label", {
            states: [],
            people: [],
            labels: [{ id: "bug", name: "Bug", color: "#f00" }],
        })
        expect(columns.map((one) => [one.name, one.items.map((i) => i.id)])).toEqual([
            ["Bug", ["a"]],
            ["No label", ["b"]],
        ])
    })

    it("sorts by priority and keeps the manual order", () => {
        const items = [item({ id: "a", priority: "low" }), item({ id: "b", priority: "urgent" })]
        expect(sortItems(items, "priority").map((one) => one.id)).toEqual(["b", "a"])
        expect(sortItems(items, "manual")).toBe(items)
    })
})

describe("Moving an item's dates", () => {
    it("moves both days, and no date it did not have", () => {
        expect(changeDays({ startDate: "", dueDate: "2026-01-10" }, 2)).toEqual({
            startDate: "",
            dueDate: "2026-01-12",
        })
        expect(changeDays({ startDate: "2026-01-01", dueDate: "2026-01-03" }, 5, "start")).toEqual({
            startDate: "2026-01-03",
            dueDate: "2026-01-03",
        })
    })
})
