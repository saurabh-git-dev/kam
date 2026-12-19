import assert from "node:assert/strict"
import test from "node:test"
import { forPage } from "../src/shared/lib/perPage.ts"

// ATL-213 B14: the wiki editor of page A must not be shown, even for one render, on page B. That render saved a
// false draft of A.
test("state kept for one page is not used on another", () => {
    const writing = { page: "a", value: { start: { id: "a", title: "A" } } }
    assert.equal(forPage(writing, "b", null), null)
    assert.equal(forPage(writing, undefined, null), null)
    assert.deepEqual(forPage(writing, "a", null), writing.value)
})
