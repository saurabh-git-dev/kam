import assert from "node:assert/strict"
import test from "node:test"
import { dropState, groupItems } from "../src/features/items/boardGroups.ts"
import { readDisplay } from "../src/features/items/boardSettings.ts"

const states = [
    { id: "cancel", stateGroup: "cancelled" },
    { id: "progress", stateGroup: "started" },
    { id: "review", stateGroup: "started" },
    { id: "todo", stateGroup: "unstarted" },
]

test("status groups keep card order and include configured empty columns", () => {
    const items = [{ stateId: "review" }, { stateId: "progress" }]
    const { group } = readDisplay('{"group":"stateGroup"}')
    const columns = groupItems(items, group, { states })
    assert.deepEqual(
        columns.map((c) => c.name),
        ["Unstarted", "Started", "Cancelled"],
    )
    assert.deepEqual(columns[1].items, items)
    assert.deepEqual(columns[2].items, [])
})

test("drops preserve the current status or enter the first regular status", () => {
    const started = states.filter((s) => s.stateGroup === "started")
    const cancelled = states.filter((s) => s.stateGroup === "cancelled")
    assert.equal(dropState(started, "review").id, "review")
    assert.equal(dropState(started, "todo").id, "progress")
    assert.equal(dropState(cancelled, "todo").id, "cancel")
})

test("assignee groups include every assigned person and only truly unassigned items", () => {
    const both = { assigneeIds: ["a", "b"] }
    const single = { assigneeIds: ["b"] }
    const empty = { assigneeIds: [] }
    const people = [
        { id: "a", name: "Alex" },
        { id: "b", name: "Blair" },
    ]
    const groups = groupItems([both, single, empty], "assignee", { people })
    assert.deepEqual(
        groups.map((group) => group.items),
        [[both], [both, single], [empty]],
    )
})

test("filters by assignee, status, cycle and module survive a saved view and drop what is not text", () => {
    const display = readDisplay('{"assignee":"none","state":"todo","cycle":"c1","module":3}')
    assert.deepEqual(display.assignees, ["none"])
    assert.equal(display.state, "todo")
    assert.equal(display.cycle, "c1")
    assert.equal(display.module, "")
})
