import assert from "node:assert/strict"
import test from "node:test"
import {
    commentsRead,
    isEngaged,
    isOwnScroll,
    readOnScreen,
} from "../src/features/items/engagement.ts"

test("someone is engaged only with the window in front and an input in the last minute", () => {
    const now = 100_000
    assert.equal(isEngaged(now, now - 59_000, true, true), true)
    assert.equal(isEngaged(now, now - 61_000, true, true), false)
    assert.equal(isEngaged(now, now - 1_000, false, true), false)
    assert.equal(isEngaged(now, now - 1_000, true, false), false)
    assert.equal(isEngaged(now, 0, true, true), false)
})

test("only a scroll right after the person’s own input is theirs", () => {
    assert.equal(isOwnScroll(10_000, 9_500), true)
    assert.equal(isOwnScroll(10_000, 8_000), false)
    assert.equal(isOwnScroll(10_000, 0), false)
})

test("a comment counts as on screen when most of it shows", () => {
    assert.equal(readOnScreen(100, 200, 0, 500), true)
    assert.equal(readOnScreen(450, 550, 0, 500), false)
    assert.equal(readOnScreen(-500, 1500, 0, 500), true)
})

test("each comment is read on its own, only while the person is engaged", () => {
    const unread = [1, 2, 3]
    assert.deepEqual(
        commentsRead({ unread, hovered: 2, onScreen: [1, 2, 3], engaged: true, ownScroll: false }),
        [2],
    )
    assert.deepEqual(
        commentsRead({ unread, onScreen: [1, 3], engaged: true, ownScroll: true }),
        [1, 3],
    )
    assert.deepEqual(
        commentsRead({ unread, onScreen: [1, 3], engaged: true, ownScroll: false }),
        [],
    )
    assert.deepEqual(
        commentsRead({ unread, hovered: 2, onScreen: [1], engaged: false, ownScroll: true }),
        [],
    )
    assert.deepEqual(
        commentsRead({ unread, hovered: 9, onScreen: [8], engaged: true, ownScroll: true }),
        [],
    )
})
