import { act, renderHook } from "@testing-library/react"
import { beforeEach, describe, expect, it } from "vitest"
import { savedArrangement, useBoardArrangement } from "./useBoardArrangement"

const key = "kam.board.main.ATL"

describe("useBoardArrangement", () => {
    beforeEach(() => localStorage.clear())

    it("starts with the board when nothing is stored", () => {
        expect(savedArrangement(key).layout).toBe("board")
    })

    it("reads the layout and the display this browser stored", () => {
        localStorage.setItem(key, JSON.stringify({ version: 3, layout: "table", sort: "due" }))
        const { layout, display } = savedArrangement(key)
        expect(layout).toBe("table")
        expect(display.sort).toBe("due")
    })

    it("turns the status groups an older version stored by itself into plain statuses", () => {
        localStorage.setItem(key, JSON.stringify({ version: 2, group: "stateGroup" }))
        expect(savedArrangement(key).display.group).toBe("state")
        localStorage.setItem(key, JSON.stringify({ version: 3, group: "stateGroup" }))
        expect(savedArrangement(key).display.group).toBe("stateGroup")
    })

    it("keeps a changed layout and display for the next visit", () => {
        const { result } = renderHook(() => useBoardArrangement("main", "ATL"))
        act(() => result.current.setLayout("calendar"))
        act(() => result.current.arrange({ labels: ["bug"] }))
        expect(result.current.layout).toBe("calendar")
        expect(result.current.display.labels).toEqual(["bug"])
        const stored = JSON.parse(localStorage.getItem(key)!)
        expect(stored).toMatchObject({ version: 3, layout: "calendar", labels: ["bug"] })
        expect(savedArrangement(key).layout).toBe("calendar")
    })
})
