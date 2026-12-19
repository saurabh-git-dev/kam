import assert from "node:assert/strict"
import test from "node:test"
import { foldMerges, mergeComments, mergeCommentText } from "../src/features/items/mergedEntries.ts"

const change = (id, at, via = "merge", field = "state") => ({ id, at, via, field })
const event = (id, at, completed = true) => ({ id, at, completed })

test("a merge is one entry: the status change takes its pull request", () => {
    const { merged, folded } = foldMerges(
        [change(1, "2026-12-16T05:00:00.000Z"), change(2, "2026-12-16T05:00:00.000Z", "")],
        [event(10, "2026-12-16T05:00:00.400Z"), event(11, "2026-12-16T05:00:00.300Z", false)],
    )
    assert.equal(merged.get(1)?.id, 10)
    assert.equal(merged.has(2), false)
    assert.deepEqual([...folded], [10])
})

test("two merges keep their own pull request, and one far away stays apart", () => {
    const { merged, folded } = foldMerges(
        [change(1, "2026-12-16T05:00:00Z"), change(2, "2026-12-16T06:00:00Z")],
        [
            event(10, "2026-12-16T06:00:01Z"),
            event(11, "2026-12-16T05:00:01Z"),
            event(12, "2026-12-16T07:00:00Z"),
        ],
    )
    assert.equal(merged.get(1)?.id, 11)
    assert.equal(merged.get(2)?.id, 10)
    assert.equal(folded.has(12), false)
})

test("without the pull request, as for someone who cannot open the repository, nothing is folded", () => {
    const { merged, folded } = foldMerges([change(1, "2026-12-16T05:00:00Z")], [])
    assert.equal(merged.size + folded.size, 0)
})

test("the bot's merge comment finds its pull request in the Comments view too, where no status change is listed", () => {
    // The Comments view lists only comments; Activity lists the status change as well. Both find the same one.
    const comments = [
        change(2, "2026-12-16T05:00:00.100Z", "merge", "comment"),
        change(3, "2026-12-16T05:00:00Z", "", "comment"),
    ]
    const events = [
        event(10, "2026-12-16T05:00:00.400Z"),
        event(11, "2026-12-16T05:00:00.200Z", false),
    ]
    const inComments = mergeComments(comments, events)
    const inActivity = mergeComments([change(1, "2026-12-16T05:00:00Z"), ...comments], events)
    assert.equal(inComments.get(2)?.id, 10)
    assert.equal(inActivity.get(2)?.id, 10)
    assert.equal(inComments.has(3), false)
    // Someone who can't open the repository has no development entry, and reads the stored words as they are.
    assert.equal(mergeComments(comments, []).size, 0)
    assert.equal(
        mergeComments([change(4, "2026-12-16T06:00:00Z", "merge", "comment")], events).size,
        0,
    )
})

test("the merge comment drops its full stop only when the pull request follows it", () => {
    assert.equal(mergeCommentText("Done: PR merged.", true), "Done: PR merged")
    assert.equal(mergeCommentText("Done: PR merged.", false), "Done: PR merged.")
})
