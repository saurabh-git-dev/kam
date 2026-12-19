import { fireEvent, screen } from "@testing-library/react"
import type { State } from "../../../items/boardDisplay"
import { describe, expect, it, vi } from "vitest"
import { StatusChoice } from "./StatusChoice"
import { fakeBoard, fakeData, fakeItem, renderBoard } from "./boardFake"

const item = fakeItem(7, { title: "Fix the login" })
const states: State[] = [
    { id: "s1", name: "Review", icon: "circle", color: "" } as State,
    { id: "s2", name: "Testing", icon: "circle", color: "" } as State,
]

function board(answer = vi.fn()) {
    const base = fakeBoard({ data: fakeData({ items: [item] }) })
    const asking = {
        id: item.id,
        key: "ATL-7",
        from: "",
        column: { id: "c", value: "", items: [], name: "Working on", states },
    }
    return { ...base, moves: { ...base.moves, asking, answer } } as typeof base
}

describe("StatusChoice", () => {
    it("names the dropped item and moves it to the picked status", async () => {
        const answer = vi.fn()
        renderBoard(<StatusChoice />, board(answer))
        const dialog = await screen.findByRole("dialog", { hidden: true })
        expect(dialog.textContent).toContain("ATL-7")
        expect(dialog.textContent).toContain("Fix the login")
        fireEvent.click(await screen.findByRole("button", { name: "Testing", hidden: true }))
        expect(answer).toHaveBeenCalledWith("s2")
    })

    it("leaves it where it was on Cancel", async () => {
        const answer = vi.fn()
        renderBoard(<StatusChoice />, board(answer))
        fireEvent.click(await screen.findByRole("button", { name: "Cancel", hidden: true }))
        expect(answer).toHaveBeenCalledWith(null)
    })
})
