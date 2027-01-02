import { act, renderHook } from "@testing-library/react"
import { beforeEach, describe, expect, it } from "vitest"
import { firstOpen, useSideFolds } from "./useSideFolds"

const sections = (subs: number) => [
    { name: "subs", count: subs },
    { name: "relations", count: 2 },
    { name: "code", count: 3 },
    { name: "watchers", count: 0 },
]

beforeEach(() => localStorage.clear())

describe("The folding sections of the side column", () => {
    it("opens the sub-items when there are any, or else the first section with entries", () => {
        expect(firstOpen(sections(5), null)).toEqual(["subs"])
        expect(firstOpen(sections(0), null)).toEqual(["relations"])
        // What the person kept open carries over, where the item has entries.
        expect(firstOpen(sections(0), ["watchers", "code"])).toEqual(["code"])
    })

    it("keeps at most two open, folding the one opened longest ago", () => {
        const { result } = renderHook(() => useSideFolds(sections(5)))
        act(() => result.current.toggle("relations"))
        act(() => result.current.toggle("code"))
        expect(["subs", "relations", "code"].map(result.current.isOpen)).toEqual([
            false,
            true,
            true,
        ])
        expect(JSON.parse(localStorage.getItem("kam.item-side.open")!)).toEqual([
            "relations",
            "code",
        ])
        act(() => result.current.toggle("code"))
        expect(result.current.isOpen("code")).toBe(false)
    })
})
