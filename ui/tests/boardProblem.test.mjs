import assert from "node:assert/strict"
import test from "node:test"
import { boardProblem } from "../src/features/board/boardProblem.ts"

// ATL-213 B16: a failed background refresh replaced the whole board with "Could not open this project".
test("a failed refresh keeps the board that is shown", () => {
    assert.equal(boardProblem(true, new Error("Could not open project")), "stale")
})

test("a board that never loaded, or that is no longer reachable, shows the error page", () => {
    assert.equal(boardProblem(false, new Error("Could not open project")), "failed")
    assert.equal(boardProblem(true, new Error("unreachable")), "unreachable")
    assert.equal(boardProblem(false, new Error("unreachable")), "unreachable")
    assert.equal(boardProblem(true, null), null)
})
