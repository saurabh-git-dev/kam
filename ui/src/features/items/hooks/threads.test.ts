import { describe, expect, it } from "vitest"
import type { Entry } from "../components/ItemPanel/context"
import { historyOf, isEntry, threadsOf } from "./useItemPanelHistory"

const said = (id: number, replyTo: number | null = null) =>
    ({ id, field: "comment", replyTo }) as Entry
const gone = (id: number, replyTo: number | null = null) =>
    ({ id, replyTo, author: "Ada", deletedBy: "Ada", mine: false }) as never

describe("Threads with deleted comments", () => {
    it("keeps a deleted comment in its place, with its replies under it", () => {
        const threads = threadsOf([said(1), said(4, 2), said(5, 1)], [gone(2), gone(3, 1)])
        expect(
            threads.map((t) => [
                t.id,
                t.first?.id,
                t.gone ? "gone" : "",
                t.replies.map((r) => r.id),
            ]),
        ).toEqual([
            [1, 1, "", [3, 5]],
            [2, undefined, "gone", [4]],
        ])
        expect(threads[0].replies.map(isEntry)).toEqual([false, true])
    })
})

describe("Links to code in the Activity tab", () => {
    it("shows the event of a link the person may open, and only the kind of one they may not", () => {
        const code = (id: number) =>
            ({
                id,
                field: "code",
                newValue: "linked",
                oldValue: "pull_request",
                at: "2026-12-1" + id,
            }) as Entry
        const detail = { history: [code(1), code(2)], pilot: [], deletedComments: [] } as never
        const known = [{ id: 1, at: "2026-12-11", completed: false, linked: true }]
        const { timeline } = historyOf(detail, "Activity", known)
        expect(timeline.map((one) => ("linked" in one ? "event " : "row ") + one.id)).toEqual([
            "row 2",
            "event 1",
        ])
    })
})
