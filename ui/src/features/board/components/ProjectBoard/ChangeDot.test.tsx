import { act, screen } from "@testing-library/react"
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"
import type { LiveChange } from "../../liveChanges"
import { fakeBoard, fakeItem, renderBoard } from "./boardFake"
import { ChangeDot } from "./ChangeDot"

const latest: LiveChange = {
    id: 9,
    itemId: "i1",
    number: 1,
    field: "state",
    at: new Date().toISOString(),
    actorName: "Kai",
    mentionsMe: false,
    newValue: "Done",
    commentId: null,
    reaction: "",
}

let state = "visible"
let seen = (_: boolean) => {}
beforeEach(() => {
    vi.useFakeTimers()
    state = "visible"
    vi.spyOn(document, "visibilityState", "get").mockImplementation(
        () => state as DocumentVisibilityState,
    )
    vi.stubGlobal(
        "IntersectionObserver",
        class {
            constructor(changed: (entries: object[]) => void) {
                seen = (isIntersecting) => act(() => changed([{ isIntersecting }]))
            }
            observe() {}
            disconnect() {}
        },
    )
})
afterEach(() => {
    vi.useRealTimers()
    vi.unstubAllGlobals()
    vi.restoreAllMocks()
})

function show(dots: [string, { count: number; latest: LiveChange }][]) {
    const forget = vi.fn()
    const board = fakeBoard()
    renderBoard(<ChangeDot item={fakeItem(1)} />, {
        ...board,
        live: { ...board.live, dots: new Map(dots), forget },
    })
    return forget
}
const pass = (time: number) => act(() => vi.advanceTimersByTime(time))

describe("The dot of a changed item", () => {
    it("is only there for an item that changed, and says what changed and by whom", () => {
        show([["i2", { count: 1, latest }]])
        expect(screen.queryByRole("img")).toBeNull()
        show([["i1", { count: 3, latest }]])
        expect(screen.getByRole("img").getAttribute("aria-label")).toMatch(
            /^Status changed to Done by Kai and 2 more, /,
        )
    })

    it("goes after 30 seconds, counted only while it is on screen in a tab in front", () => {
        const forget = show([["i1", { count: 1, latest }]])
        pass(60_000)
        expect(forget).not.toHaveBeenCalled()
        seen(true)
        pass(20_000)
        state = "hidden"
        act(() => void document.dispatchEvent(new Event("visibilitychange")))
        pass(60_000)
        expect(forget).not.toHaveBeenCalled()
        state = "visible"
        act(() => void document.dispatchEvent(new Event("visibilitychange")))
        pass(9_000)
        expect(forget).not.toHaveBeenCalled()
        pass(2_000)
        expect(forget).toHaveBeenCalledWith("i1")
    })
})
