import { act, fireEvent, render, screen } from "@testing-library/react"
import { useState } from "react"
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"
import { useWindowedRows } from "./windowedRows"

// jsdom lays nothing out: every row is 40 pixels high, and the list starts `scrolled` pixels above the window.
let scrolled = 0
beforeEach(() => {
    scrolled = 0
    vi.spyOn(Element.prototype, "getBoundingClientRect").mockImplementation(function (
        this: Element,
    ) {
        const height = this.hasAttribute("data-row") ? 40 : 0
        const top = this.hasAttribute("data-list") ? -scrolled : 0
        return { top, bottom: top + height, height, left: 0, right: 0, width: 0 } as DOMRect
    })
    vi.spyOn(window, "requestAnimationFrame").mockImplementation((run) => {
        run(0)
        return 0
    })
})
afterEach(() => vi.restoreAllMocks())

function Rows({ count, keep }: { count: number; keep?: number[] }) {
    const [picked, setPicked] = useState(new Set<number>())
    const rows = useWindowedRows(count, { keep })
    return (
        <ul data-list {...rows.list}>
            {rows.parts.map((part) =>
                "space" in part ? (
                    <li key={part.key} aria-hidden style={{ height: part.space }} />
                ) : (
                    <li key={part.key} data-row={part.index}>
                        <button
                            type="button"
                            aria-pressed={picked.has(part.index)}
                            onClick={() => setPicked(new Set(picked).add(part.index))}
                        >
                            Row {part.index}
                        </button>
                    </li>
                ),
            )}
        </ul>
    )
}

const row = (index: number) => screen.queryByRole("button", { name: "Row " + index })
const scrollTo = (top: number) =>
    act(() => {
        scrolled = top
        fireEvent.scroll(window)
    })

describe("A long list drawn in a window", () => {
    it("draws a short list whole", () => {
        render(<Rows count={80} />)
        expect(screen.getAllByRole("button")).toHaveLength(80)
    })

    it("draws only the rows in view, and follows the scrolling", () => {
        render(<Rows count={2000} />)
        expect(row(0)).not.toBeNull()
        expect(row(500)).toBeNull()
        expect(screen.getAllByRole("button").length).toBeLessThan(60)
        scrollTo(500 * 40)
        expect(row(500)).not.toBeNull()
        expect(row(0)).toBeNull()
    })

    it("keeps the focused row, its selection and the rows asked for, wherever the list is scrolled", () => {
        render(<Rows count={2000} keep={[1500]} />)
        fireEvent.click(row(3)!)
        act(() => row(3)!.focus())
        scrollTo(800 * 40)
        expect(document.activeElement).toBe(row(3))
        expect(row(3)!.getAttribute("aria-pressed")).toBe("true")
        expect(row(1500)).not.toBeNull()
        expect(row(100)).toBeNull()
    })

    it("has the next row drawn when the keyboard moves to the last drawn one", () => {
        render(<Rows count={2000} />)
        const last = Math.max(
            ...screen.getAllByRole("button").map((one) => Number(one.parentElement!.dataset.row)),
        )
        expect(row(last + 1)).toBeNull()
        act(() => row(last)!.focus())
        // The browser scrolls the focused row into view.
        scrollTo((last + 1) * 40 - innerHeight)
        expect(row(last + 1)).not.toBeNull()
    })
})
