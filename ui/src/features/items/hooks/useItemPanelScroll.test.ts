import { act, renderHook } from "@testing-library/react"
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"
import { markLinked } from "../../../shared/components/linked"
import { useItemPanelScroll } from "./useItemPanelScroll"

let hash = ""
let resized = () => {}
beforeEach(() => {
    vi.useFakeTimers({ toFake: ["Date"] })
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
afterEach(() => {
    vi.useRealTimers()
    document.body.replaceChildren()
})
vi.mock("../../../shared/components/linked", () => ({ useHash: () => hash, markLinked: vi.fn() }))

const view = 500
const rect = (top: number, height: number) => ({ top, bottom: top + height, height }) as DOMRect

/** A list 500 high whose comments have heights, 100 unless said otherwise. jsdom lays nothing out itself. */
function tab(link: string, pages: number[][], heights: Record<number, number> = {}) {
    hash = link
    const area = document.createElement("div")
    document.body.append(area)
    const height = (one: number) => heights[one] ?? 100
    let top = 0
    const state = {
        read: 1,
        pending: true,
        added: 0,
        unread: [] as number[],
        unreadPending: false,
        fetching: false,
        mine: [] as number[],
    }
    const drawn = () =>
        state.pending
            ? []
            : pages
                  .slice(0, state.read)
                  .flat()
                  .toSorted((a, b) => a - b)
    const end = () => Math.max(0, drawn().reduce((sum, one) => sum + height(one), 0) - view)
    Object.defineProperties(area, {
        clientHeight: { value: view },
        scrollHeight: { get: () => end() + view },
        scrollTop: { get: () => Math.min(top, end()) },
    })
    area.getBoundingClientRect = () => rect(0, view)
    area.scrollTo = ((to: { top: number }) => {
        top = Math.max(0, Math.min(end(), to.top))
    }) as typeof area.scrollTo
    const topOf = (one: number) =>
        drawn()
            .filter((each) => each < one)
            .reduce((sum, each) => sum + height(each), 0) - area.scrollTop
    function draw() {
        area.replaceChildren(
            ...drawn().map((one) => {
                const line = document.createElement("p")
                line.id = "comment-" + one
                line.getBoundingClientRect = () => rect(topOf(one), height(one))
                Object.defineProperty(line, "offsetHeight", { get: () => height(one) })
                line.scrollIntoView = vi.fn()
                return line
            }),
        )
    }
    const loadMore = vi.fn((): undefined => {
        state.read++
    })
    const feed = { current: area }
    const props = () => ({
        feed,
        current: "Comments" as const,
        setTab: vi.fn(),
        comments: drawn(),
        others: drawn().filter((one) => !state.mine.includes(one)),
        reading: {
            pending: state.pending,
            error: null,
            more: state.read < pages.length,
            loadingMore: false,
            fetching: state.fetching,
            loadMore,
        },
        ready: true,
        split: false,
        added: state.added,
        firstUnread: state.unread[0] ?? 0,
        unreadPending: state.unreadPending,
    })
    const hook = renderHook((p) => useItemPanelScroll(p), { initialProps: props() })
    const render = (change: Partial<typeof state> = {}) => {
        Object.assign(state, change)
        draw()
        act(() => hook.rerender(props()))
    }
    return {
        area,
        loadMore,
        render,
        readAll: () => pages.forEach(() => render()),
        /** Where a comment starts in the view. */
        at: topOf,
        below: () => end() - area.scrollTop,
        now: () => hook.result.current,
        grow: (one: number, to: number) => {
            heights[one] = to
            act(() => resized())
        },
        scrollTo: (to: number, noticedAfter = 0) => {
            top = to
            act(() => {
                area.dispatchEvent(new Event("wheel"))
                vi.setSystemTime(Date.now() + noticedAfter)
                area.dispatchEvent(new Event("scroll"))
            })
        },
    }
}

const range = (from: number, to: number) =>
    Array.from({ length: to - from + 1 }, (_, i) => from + i)
const twenty = () => [range(101, 120)]
const paged = [range(301, 320), range(201, 220), range(101, 120)]

describe("A link to a comment", () => {
    it("reads older pages until the comment is there, then holds it in the middle and marks it once", () => {
        const t = tab("comment-210", paged)
        t.render({ pending: false })
        t.readAll()
        expect(t.loadMore).toHaveBeenCalledTimes(1)
        expect(t.at(210)).toBe(200)
        t.grow(205, 400)
        expect(t.at(210)).toBe(200)
        expect(markLinked).toHaveBeenCalledTimes(1)
    })

    it("reads to the last page for a comment that is not there, and shows the newest", () => {
        const t = tab("comment-999", paged)
        t.render({ pending: false })
        t.readAll()
        expect(t.loadMore).toHaveBeenCalledTimes(2)
        expect(t.below()).toBe(0)
    })

    it("stays when an older comment is unread", () => {
        const t = tab("comment-115", twenty())
        t.render({ pending: false })
        t.render({ unread: [103] })
        expect(t.at(115)).toBe(200)
        expect(t.now().newFrom).toBe(0)
    })

    it("to the first unread comment shows it at the top, under the line", () => {
        const t = tab("comment-110", twenty())
        t.render({ pending: false, unread: [110, 111] })
        expect(t.at(110)).toBe(8)
        expect(t.now().newFrom).toBe(110)
    })
})

describe("Opening the comments", () => {
    it("shows the newest, and keeps it while they settle and older pages come", () => {
        const t = tab("", paged)
        t.render({ pending: false })
        expect(t.below()).toBe(0)
        t.grow(318, 700)
        t.render({ read: 2 })
        expect(t.below()).toBe(0)
    })

    it("holds the first unread one at the top while others grow, also once it is read", () => {
        const t = tab("", twenty())
        t.render({ pending: false, unread: [108, 109] })
        expect(t.at(108)).toBe(8)
        t.grow(104, 900)
        t.render({ unread: [109] })
        expect(t.at(108)).toBe(8)
        expect(t.now().newFrom).toBe(108)
    })

    it("reads older pages until the first unread one is there", () => {
        const t = tab("", paged)
        t.render({ pending: false, unread: [205, 301] })
        t.readAll()
        expect(t.loadMore).toHaveBeenCalledTimes(1)
        expect(t.at(205)).toBe(8)
    })

    it("goes on looking for the first unread one when a comment arrives meanwhile", () => {
        const pages = [range(301, 320), range(201, 220)]
        const t = tab("", pages)
        t.loadMore.mockImplementation(() => undefined)
        t.render({ pending: false, unread: [205, 301] })
        pages[0].push(321)
        t.render()
        t.render({ read: 2 })
        expect(t.at(205)).toBe(8)
    })

    it("asks for the older page again when reading the comments again stopped it", () => {
        const t = tab("", paged)
        t.loadMore.mockImplementation(() => undefined)
        t.render({ pending: false, unread: [205, 301] })
        t.render({ fetching: true })
        expect(t.loadMore).toHaveBeenCalledTimes(1)
        t.render({ fetching: false })
        expect(t.loadMore).toHaveBeenCalledTimes(2)
    })

    it("goes to the first unread one when what is unread is known later, unless the reader moved", () => {
        const t = tab("", twenty())
        t.render({ pending: false, unreadPending: true })
        t.render({ unreadPending: false, unread: [108] })
        expect(t.at(108)).toBe(8)

        const moved = tab("", twenty())
        moved.render({ pending: false, unreadPending: true })
        moved.scrollTo(300)
        moved.render({ unreadPending: false, unread: [108] })
        expect(moved.area.scrollTop).toBe(300)
    })
})

const arrives = (t: ReturnType<typeof tab>, page: number[], one: number) => {
    page.push(one)
    t.render({ unread: [one] })
}

describe("A comment that arrives", () => {
    it("is followed at the end, also when a full page keeps its length and after a click", () => {
        const pages = twenty()
        const t = tab("", pages)
        t.render({ pending: false })
        t.area.dispatchEvent(new Event("pointerdown"))
        pages[0].shift()
        arrives(t, pages[0], 121)
        expect(t.below()).toBe(0)
        expect(t.now().arrived).toBeUndefined()
    })

    it("shows from its start when it is taller than the view", () => {
        const pages = twenty()
        const t = tab("", pages, { 121: 1300 })
        t.render({ pending: false })
        arrives(t, pages[0], 121)
        expect(t.at(121)).toBe(8)
    })

    it("leaves a reader who scrolled up in place, and is told and shown on request", () => {
        const pages = twenty()
        const t = tab("", pages)
        t.render({ pending: false })
        t.scrollTo(300)
        arrives(t, pages[0], 121)
        arrives(t, pages[0], 122)
        expect(t.area.scrollTop).toBe(300)
        expect(t.now().arrived).toEqual({ ids: [121, 122], side: "below" })
        act(() => t.now().showArrived())
        expect(t.below()).toBe(0)
        expect(t.now()).toMatchObject({ arrived: undefined, newFrom: 121 })
    })

    it("is followed again by a reader who scrolled back to the end", () => {
        const pages = twenty()
        const t = tab("", pages)
        t.render({ pending: false })
        t.scrollTo(300)
        // A slow page notices it late.
        t.scrollTo(1500, 1000)
        arrives(t, pages[0], 121)
        expect(t.below()).toBe(0)
    })

    it("is not told when it is the person's own", () => {
        const pages = twenty()
        const t = tab("", pages)
        t.render({ pending: false })
        t.scrollTo(300)
        pages[0].push(121)
        t.render({ mine: [121] })
        expect(t.now().arrived).toBeUndefined()
        t.render({ added: 1 })
        expect(t.below()).toBe(0)
    })
})

it("leaves the list to someone who writes in it", () => {
    const t = tab("", twenty())
    t.render({ pending: false })
    const reply = document.createElement("textarea")
    t.area.append(reply)
    reply.focus()
    t.grow(118, 400)
    expect(t.below()).toBe(300)
})

it("shows a reply just posted in its thread", () => {
    const t = tab("", [[120, 121, 125]])
    t.render({ pending: false })
    t.now().revealNewest()
    expect(document.getElementById("comment-125")!.scrollIntoView).toHaveBeenCalledWith({
        block: "nearest",
    })
})
