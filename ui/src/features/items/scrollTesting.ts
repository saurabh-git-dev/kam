import { act, renderHook } from "@testing-library/react"
import { vi } from "vitest"
import { useItemPanelScroll } from "./hooks/useItemPanelScroll"

/** What the test's stand-ins for the address and the ResizeObserver read and set. */
export const opened = { link: "", resized: () => {} }

const view = 500
const rect = (top: number, height: number) => ({ top, bottom: top + height, height }) as DOMRect

/** A list 500 high whose comments have heights, 100 unless said otherwise. jsdom lays nothing out itself. */
export function tab(link: string, pages: number[][], heights: Record<number, number> = {}) {
    opened.link = link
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
            act(() => opened.resized())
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

export const range = (from: number, to: number) =>
    Array.from({ length: to - from + 1 }, (_, i) => from + i)
