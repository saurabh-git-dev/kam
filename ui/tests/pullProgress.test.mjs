import assert from "node:assert/strict"
import test from "node:test"
import { progressWords } from "../src/features/items/pullProgress.ts"

test("progress of a pull request reads review first, then checks", () => {
    assert.deepEqual(progressWords({ review: "changes_requested", checks: "failed" }), [
        "Changes requested",
        "Checks failed",
    ])
    assert.deepEqual(progressWords({ review: "approved" }), ["Approved"])
    assert.deepEqual(progressWords({ checks: "running" }), ["Checks running"])
})

test("nothing is said when the host told nothing, or something unknown", () => {
    assert.deepEqual(progressWords(undefined), [])
    assert.deepEqual(progressWords({}), [])
    assert.deepEqual(progressWords({ review: "maybe", checks: "skipped" }), [])
})
