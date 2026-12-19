import { fireEvent, screen, within } from "@testing-library/react"
import { describe, expect, it, vi } from "vitest"
import { BoardSurface } from "./BoardSurface"
import { fakeBoard, fakeData, fakeItem, renderBoard } from "./boardFake"

const items = [
    fakeItem(1, { title: "Write the plan", labelIds: ["bug"] }),
    fakeItem(2, { title: "Ship it", stateId: "done" }),
]

describe("BoardSurface", () => {
    it("shows a lane per status with its cards and their count", () => {
        renderBoard(<BoardSurface />, fakeBoard({ data: fakeData({ items }) }))
        const todo = screen.getByRole("region", { name: "Todo" })
        expect(within(todo).getByRole("button", { name: "Write the plan" })).toBeTruthy()
        expect(within(todo).getByText("Bug")).toBeTruthy()
        expect(
            within(screen.getByRole("region", { name: "Done" })).getByText("Ship it"),
        ).toBeTruthy()
        expect(screen.getByRole("button", { name: "Add to Todo" })).toBeTruthy()
    })

    it("opens an item from its title and from a click on its card", () => {
        const openItem = vi.fn()
        renderBoard(<BoardSurface />, fakeBoard({ data: fakeData({ items }), openItem }))
        fireEvent.click(screen.getByRole("button", { name: "Ship it" }))
        fireEvent.click(screen.getByText("Write the plan").closest("li")!)
        expect(openItem.mock.calls).toEqual([["i2"], ["i1"]])
    })

    it("lists the items under their group in the list layout, each with its menu and +", () => {
        renderBoard(<BoardSurface />, fakeBoard({ data: fakeData({ items }), layout: "list" }))
        expect(screen.getByRole("heading", { name: /^Todo 1/ })).toBeTruthy()
        expect(screen.getByRole("button", { name: "Add to Todo" })).toBeTruthy()
        expect(screen.getByRole("button", { name: "Menu of Todo" })).toBeTruthy()
    })

    it("has a row per item in the table, with the shown properties", () => {
        renderBoard(<BoardSurface />, fakeBoard({ data: fakeData({ items }), layout: "table" }))
        const headers = screen.getAllByRole("columnheader").map((cell) => cell.textContent)
        expect(headers.slice(0, 4)).toEqual(["Work item", "Title", "Status", "Priority"])
        expect(screen.getByRole("row", { name: /ATL-2 Ship it Done/ })).toBeTruthy()
    })

    it("picks items with checkboxes while selecting", () => {
        const pick = vi.fn()
        renderBoard(
            <BoardSurface />,
            fakeBoard({
                data: fakeData({ items }),
                selection: new Set(["i2"]),
                selecting: true,
                pick,
            }),
        )
        expect((screen.getByLabelText("Select ATL-2") as HTMLInputElement).checked).toBe(true)
        fireEvent.click(screen.getByLabelText("Select ATL-1"))
        expect(pick).toHaveBeenCalledWith("i1", false)
    })

    it("says what to do when there are no items, by what the person may do", () => {
        const openCreate = vi.fn()
        renderBoard(<BoardSurface />, fakeBoard({ openCreate }))
        expect(screen.getByText("No work items yet")).toBeTruthy()
        fireEvent.click(screen.getByRole("button", { name: "Add item" }))
        expect(openCreate).toHaveBeenCalled()
        renderBoard(<BoardSurface />, fakeBoard({ data: fakeData({ canEdit: false }) }))
        expect(screen.getByText("Items appear here when someone adds them.")).toBeTruthy()
    })

    it("tells when the filters leave nothing", () => {
        renderBoard(
            <BoardSurface />,
            fakeBoard({ data: fakeData({ items }) }, { label: "bug", state: "done" }),
        )
        expect(screen.getByRole("status").textContent).toContain("No work items match this view")
    })
})
