import assert from "node:assert/strict"
import test from "node:test"
import { boardQuery, olderLeft, showOlder } from "../src/features/board/boardRequest.ts"

const none = {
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

// ATL-223: the board loads open and recent work, and asks for the rest.
test("an unfiltered board asks for nothing more", () => {
    assert.equal(boardQuery(none), "")
})

test("filters, the search and older pages go to the server", () => {
    const query = new URLSearchParams(
        boardQuery({
            ...none,
            search: "  login bug ",
            assignee: "none",
            mine: true,
            older: { b: 100, a: 50, c: 0 },
        }),
    )
    assert.equal(query.get("search"), "login bug")
    assert.equal(query.get("assignee"), "none")
    assert.equal(query.get("mine"), "1")
    assert.equal(query.get("older"), "a:50,b:100")
    assert.equal(query.has("label"), false)
})

test("a date range replaces older pages", () => {
    const query = new URLSearchParams(
        boardQuery({
            ...none,
            older: { a: 50 },
            range: { from: "2026-01-01", to: "2026-02-01" },
        }),
    )
    assert.equal(query.get("from"), "2026-01-01")
    assert.equal(query.get("to"), "2026-02-01")
    assert.equal(query.has("older"), false)
})

test("show older adds a page only where work is left", () => {
    const left = { done: 120, cancelled: 0 }
    assert.equal(olderLeft(left, ["done", "cancelled"]), 120)
    assert.deepEqual(showOlder({ done: 50 }, left, ["done", "cancelled"]), {
        done: 100,
    })
    assert.equal(olderLeft(undefined, ["done"]), 0)
})
