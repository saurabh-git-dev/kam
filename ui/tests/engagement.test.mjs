import assert from "node:assert/strict"
import test from "node:test"
import { isEngaged, readByNow, readOnScreen } from "../src/features/items/engagement.ts"

test("someone is engaged only with the window in front and an input in the last minute", () => {
    const now = 100_000
    assert.equal(isEngaged(now, now - 59_000, true, true), true)
    assert.equal(isEngaged(now, now - 61_000, true, true), false)
    assert.equal(isEngaged(now, now - 1_000, false, true), false)
    assert.equal(isEngaged(now, now - 1_000, true, false), false)
    assert.equal(isEngaged(now, 0, true, true), false)
})

test("a comment counts as on screen when most of it shows", () => {
    assert.equal(readOnScreen(100, 200, 0, 500), true)
    assert.equal(readOnScreen(450, 550, 0, 500), false)
    assert.equal(readOnScreen(-500, 1500, 0, 500), true)
})

test("a comment is read after a second on screen without a break", () => {
    const shown = new Map()
    assert.deepEqual(readByNow(shown, [1, 2], 500), [])
    assert.deepEqual(readByNow(shown, [1], 500), [1])
    assert.deepEqual(readByNow(shown, [2], 500), [])
    assert.deepEqual(readByNow(shown, [2], 500), [2])
})
