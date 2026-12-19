import { describe, expect, it } from "vitest"
import { ViewColumnToJSON } from "@kam/api"
import { readDisplay, viewColumns, type Item, type State } from "./boardDisplay"

const states: State[] = [
    { id: "todo", name: "Todo", icon: "circle", color: "#2563eb" },
    { id: "doing", name: "In Progress", icon: "progress", color: "#d97706" },
    { id: "review", name: "In Review", icon: "review", color: "#7c3aed" },
    { id: "done", name: "Done", icon: "done", color: "#16a34a" },
    { id: "qa", name: "QA", icon: "flask", color: "#000000" },
]
const item = (id: string, stateId: string, priority = "none", number = 1) =>
    ({ id, stateId, priority, number, createdAt: "2026-01-0" + number, title: id }) as Item

describe("viewColumns", () => {
    const items = [
        item("a", "review", "low", 1),
        item("b", "doing", "high", 2),
        item("c", "done", "none", 3),
    ]
    const columns = viewColumns(
        items,
        [
            { id: "t", name: "Todo", states: ["todo"] },
            { id: "p", name: "In Progress", states: ["doing", "review"], sort: "status" },
            { id: "d", name: "Completed", states: ["done"], hidden: true },
        ],
        states,
        "priority",
    )

    it("puts several statuses in one column, hides hidden ones and adds new statuses at the end", () => {
        expect(columns.map((c) => c.name)).toEqual(["Todo", "In Progress", "QA"])
        expect(columns[2].isNew).toBe(true)
        expect(columns[1].icon).toBe("progress")
    })

    it("leaves out removed statuses instead of adding a new column for them", () => {
        const kept = viewColumns(
            items,
            [{ id: "t", name: "Todo", states: ["todo"] }],
            states,
            "manual",
            ["doing", "review", "done"],
        )
        expect(kept.map((c) => c.name)).toEqual(["Todo", "QA"])
    })

    it("sorts a column by status, then by the view's order", () => {
        expect(columns[1].items.map((i) => i.id)).toEqual(["b", "a"])
    })
})

it("reads a view's columns and picked statuses, and drops what it doesn't know", () => {
    const display = readDisplay(
        JSON.stringify({
            states: ["todo", 3],
            columns: [{ id: "x", name: "X", states: ["todo"], sort: "status" }, { name: "no id" }],
        }),
    )
    expect(display.states).toEqual(["todo"])
    expect(display.columns).toEqual([
        {
            id: "x",
            name: "X",
            states: ["todo"],
            sort: "status",
            hidden: false,
            icon: undefined,
            color: undefined,
        },
    ])
})

describe("a column's default status", () => {
    const column = { id: "w", name: "Working", states: ["doing", "review"], defaultState: "review" }

    it("is read back from a stored view", () => {
        const display = readDisplay(JSON.stringify({ group: "state", columns: [column] }))
        expect(display.columns?.[0].defaultState).toBe("review")
    })

    it("is sent when a view is saved", () => {
        expect(ViewColumnToJSON(column)).toMatchObject({ defaultState: "review" })
    })
})
