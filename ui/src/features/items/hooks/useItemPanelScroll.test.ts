import { act, renderHook } from "@testing-library/react"
import { beforeEach, describe, expect, it, vi } from "vitest"
import { showLinked } from "../../../shared/components/linked"
import { useItemPanelScroll } from "./useItemPanelScroll"

let hash = ""
// The list's size changes, as when its comments are laid out after they are first drawn.
let resized = () => {}
beforeEach(() => {
    vi.stubGlobal(
        "ResizeObserver",
        class {
            constructor(changed: () => void) {
                resized = changed
            }
            observe() {}
            disconnect() {}
        },
    )
    vi.stubGlobal("requestAnimationFrame", (run: () => void) => (run(), 0))
})
vi.mock("../../../shared/components/linked", () => ({ useHash: () => hash, showLinked: vi.fn() }))

/** The Comments tab over pages of comment ids, newest page first, read one at a time as the hook asks. */
function tab(link: string, pages: number[][]) {
    hash = link
    const feed = { current: document.createElement("div") }
    const scrollTo = vi.fn()
    feed.current.scrollTo = scrollTo
    // A comment is drawn when its page is read.
    const drawn = new Map<number, HTMLElement>()
    vi.spyOn(document, "getElementById").mockImplementation(
        (id) => [...drawn].find(([one]) => "comment-" + one === id)?.[1] ?? null,
    )
    const state = { read: 1, pending: true, added: 0 }
    const loadMore = vi.fn((): undefined => {
        state.read++
    })
    const props = () => {
        const comments = state.pending ? [] : pages.slice(0, state.read).flat()
        for (const one of comments) {
            if (drawn.has(one)) continue
            const line = document.createElement("li")
            line.scrollIntoView = vi.fn()
            drawn.set(one, line)
        }
        return {
            feed,
            current: "Comments" as const,
            setTab: vi.fn(),
            comments,
            reading: {
                pending: state.pending,
                error: null,
                more: state.read < pages.length,
                loadingMore: false,
                loadMore,
            },
            ready: true,
            split: false,
            added: state.added,
            unreadComments: [],
        }
    }
    const hook = renderHook((p) => useItemPanelScroll(p), { initialProps: props() })
    const render = (change: Partial<typeof state> = {}) => {
        Object.assign(state, change)
        act(() => hook.rerender(props()))
    }
    return {
        loadMore,
        scrollTo,
        render,
        readAll: () => pages.forEach(() => render()),
        area: feed.current,
        drawn,
        hook,
    }
}

const pages = [
    [120, 121, 122],
    [80, 81, 82],
    [40, 41, 42],
    [1, 2, 3],
]

describe("A link to a comment", () => {
    it("reads older pages until the comment is there, then stops", () => {
        const t = tab("comment-41", pages)
        t.render({ pending: false })
        t.readAll()
        expect(t.loadMore).toHaveBeenCalledTimes(2)
        expect(showLinked).toHaveBeenCalled()
        expect(t.scrollTo).not.toHaveBeenCalled()
    })

    it("reads to the last page for a comment that is not there, and lets it be", () => {
        const t = tab("comment-999", pages)
        t.render({ pending: false })
        t.readAll()
        expect(t.loadMore).toHaveBeenCalledTimes(3)
    })

    it("reads nothing more for a comment on the first page", () => {
        const t = tab("comment-121", pages)
        t.render({ pending: false })
        t.readAll()
        expect(t.loadMore).not.toHaveBeenCalled()
    })
})

describe("The Comments tab", () => {
    it("shows the newest comment once the first page is there, and stays put as older pages come", () => {
        const t = tab("", pages)
        expect(t.scrollTo).not.toHaveBeenCalled()
        t.render({ pending: false })
        expect(t.scrollTo).toHaveBeenCalledTimes(1)
        t.render({ read: 2 })
        t.render({ read: 3 })
        expect(t.scrollTo).toHaveBeenCalledTimes(1)
    })

    it("shows the newest again after the person adds a comment", () => {
        const t = tab("", pages)
        t.render({ pending: false })
        t.render({ added: 1 })
        expect(t.scrollTo).toHaveBeenCalledTimes(2)
    })

    it("opened by a plain link, keeps the newest in view while the comments settle, until the reader scrolls", () => {
        const t = tab("", pages)
        t.render({ pending: false })
        act(() => resized())
        expect(t.scrollTo).toHaveBeenCalledTimes(2)
        t.area.dispatchEvent(new Event("wheel"))
        act(() => resized())
        expect(t.scrollTo).toHaveBeenCalledTimes(2)
    })

    it("shows a reply just posted in its thread", () => {
        const t = tab("", [[120, 121, 125]])
        t.render({ pending: false })
        t.hook.result.current.revealNewest()
        expect(t.drawn.get(125)!.scrollIntoView).toHaveBeenCalledWith({ block: "nearest" })
    })
})
