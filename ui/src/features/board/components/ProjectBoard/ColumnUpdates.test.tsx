import { act, fireEvent, screen, within } from "@testing-library/react"
import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { beforeEach, afterEach, describe, expect, it, vi } from "vitest"
import { BoardContext } from "../../hooks/useBoard"
import type { BoardPage } from "../../hooks/useBoardPage"
import { unreadByItem, type LiveChange } from "../../liveChanges"
import { BoardSurface } from "./BoardSurface"
import { fakeBoard, fakeData, fakeItem, renderBoard } from "./boardFake"

const change = (number: number): LiveChange => ({
    id: number,
    itemId: "i" + number,
    number,
    field: "comment",
    at: new Date().toISOString(),
    actorName: "Kai",
    mentionsMe: false,
    newValue: "",
    commentId: null,
    reaction: "",
})
const items = [
    fakeItem(1),
    fakeItem(2),
    fakeItem(3, { stateId: "done" }),
    fakeItem(4, { stateId: "done" }),
]

let watched: Map<Element, (entries: object[]) => void>
const scrolled = vi.fn()
beforeEach(() => {
    watched = new Map()
    vi.stubGlobal(
        "IntersectionObserver",
        class {
            node?: Element
            constructor(private changed: (entries: object[]) => void) {}
            observe(node: Element) {
                this.node = node
                watched.set(node, this.changed)
            }
            disconnect() {
                if (this.node) watched.delete(this.node)
            }
        },
    )
    vi.stubGlobal(
        "ResizeObserver",
        class {
            observe() {}
            unobserve() {}
            disconnect() {}
        },
    )
    vi.stubGlobal("matchMedia", () => ({
        matches: true,
        addEventListener() {},
        removeEventListener() {},
    }))
    scrolled.mockReset()
    Element.prototype.scrollIntoView = function () {
        scrolled(within(this as HTMLElement).getByText(/^Item \d/).textContent)
    }
    Element.prototype.animate = vi.fn()
})
afterEach(() => vi.unstubAllGlobals())

/** A board with new updates on these items. */
function board(unread: number[], part: Partial<BoardPage> = {}) {
    const page = fakeBoard({ data: fakeData({ items }), ...part })
    return { ...page, live: { ...page.live, highlights: unreadByItem(unread.map(change)) } }
}
/** The browser tells how much of a card shows, here one of 300 by 100. */
function look(title: string, width: number, height: number, card = { width: 300, height: 100 }) {
    const row = screen.getByText(title).closest("li,tr")!
    const [, changed] = [...watched].find(([node]) => row.contains(node))!
    act(() =>
        changed([
            {
                isIntersecting: width * height > 0,
                intersectionRect: { width, height },
                boundingClientRect: card,
                rootBounds: { width: 390, height: 600 },
            },
        ]),
    )
}
const away = (title: string) => look(title, 0, 0)
const dots = () =>
    screen.queryAllByRole("button", { name: /new update/ }).map((dot) => dot.ariaLabel)

describe("The dot of a column with new updates", () => {
    it("is there only while a marked card is out of view, and counts those", () => {
        renderBoard(<BoardSurface />, board([1, 2, 3]))
        expect(dots()).toEqual([])
        away("Item 1")
        expect(dots()).toEqual(["1 item with a new update"])
        away("Item 2")
        const todo = screen.getByRole("region", { name: "Todo" })
        expect(within(todo).getByRole("button", { name: "2 items with new updates" })).toBeTruthy()
        expect(dots()).toHaveLength(1)
        look("Item 1", 300, 100)
        look("Item 2", 300, 100)
        expect(dots()).toEqual([])
    })

    it("takes a card as seen when half of it shows, and a row wider than the screen too", () => {
        renderBoard(<BoardSurface />, board([1]))
        for (const [width, height, seen] of [
            [300, 40, false],
            [100, 100, false],
            [300, 60, true],
        ] as const) {
            look("Item 1", width, height)
            expect(dots()).toHaveLength(seen ? 0 : 1)
        }
        away("Item 1")
        look("Item 1", 390, 50, { width: 850, height: 50 })
        expect(dots()).toEqual([])
    })

    it.each(["list", "table"] as const)("is on the headings of the %s too", (layout) => {
        renderBoard(<BoardSurface />, board([3], { layout }))
        away("Item 3")
        expect(dots()).toEqual(["1 item with a new update"])
    })

    it("scrolls to the first card out of view", () => {
        renderBoard(<BoardSurface />, board([1, 3, 4]))
        away("Item 3")
        away("Item 4")
        fireEvent.click(screen.getByRole("button", { name: "2 items with new updates" }))
        expect(scrolled.mock.calls).toEqual([["Item 3"]])
    })

    it("loads older work down to a card that is not loaded, then scrolls to it", () => {
        const setOlder = vi.fn()
        const old = fakeItem(9, { stateId: "done" })
        const data = fakeData({ items, older: { done: 70 } })
        const before = board([9], { data })
        const page = {
            ...before,
            filters: { ...before.filters, setOlder },
            unloaded: fakeBoard({ data: fakeData({ items: [old] }) }).view.columns,
        }
        const { rerender } = renderBoard(<BoardSurface />, page)
        const show = (next: BoardPage) =>
            rerender(
                <QueryClientProvider client={new QueryClient()}>
                    <BoardContext value={next}>
                        <BoardSurface />
                    </BoardContext>
                </QueryClientProvider>,
            )
        const done = screen.getByRole("region", { name: "Done" })
        fireEvent.click(within(done).getByRole("button", { name: "1 item with a new update" }))
        expect(setOlder.mock.calls).toEqual([[{ done: 50 }]])
        expect(scrolled).not.toHaveBeenCalled()
        show(board([9], { data: fakeData({ items: [...items, old], older: { done: 20 } }) }))
        expect(scrolled.mock.calls).toEqual([["Item 9"]])
        expect(dots()).toEqual([])
    })
})
