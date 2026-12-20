import { act, renderHook } from "@testing-library/react"
import { describe, expect, it, vi } from "vitest"
import { useItemPanelScroll } from "./useItemPanelScroll"

let hash = ""
vi.mock("../../../shared/components/linked", () => ({ useHash: () => hash, showLinked: vi.fn() }))

/** Pages of comment ids, newest page first, read one at a time as the hook asks for the next. */
function linkTo(comment: number, pages: number[][]) {
    hash = "comment-" + comment
    const feed = { current: document.createElement("div") }
    feed.current.scrollTo = vi.fn()
    let read = 1
    const loadMore = vi.fn((): undefined => {
        read++
    })
    const props = () => ({
        feed,
        current: "Comments" as const,
        setTab: vi.fn(),
        comments: pages.slice(0, read).flat(),
        reading: {
            pending: false,
            error: null,
            more: read < pages.length,
            loadingMore: false,
            loadMore,
        },
        ready: true,
        split: false,
        added: 0,
        unreadComments: [],
    })
    const hook = renderHook((p) => useItemPanelScroll(p), { initialProps: props() })
    // Each page read is a new render, as the query's answer would be.
    for (let i = 0; i < pages.length; i++) act(() => hook.rerender(props()))
    return loadMore
}

const pages = [
    [120, 121, 122],
    [80, 81, 82],
    [40, 41, 42],
    [1, 2, 3],
]

describe("A link to a comment", () => {
    it("reads older pages until the comment is there, then stops", () => {
        expect(linkTo(41, pages)).toHaveBeenCalledTimes(2)
    })

    it("reads to the last page for a comment that is not there, and lets it be", () => {
        expect(linkTo(999, pages)).toHaveBeenCalledTimes(3)
    })

    it("reads nothing more for a comment on the first page", () => {
        expect(linkTo(121, pages)).not.toHaveBeenCalled()
    })
})
