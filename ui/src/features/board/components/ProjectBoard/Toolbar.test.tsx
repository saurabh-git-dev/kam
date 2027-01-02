import userEvent from "@testing-library/user-event"
import { fireEvent, screen } from "@testing-library/react"
import { describe, expect, it, vi } from "vitest"
import { FilterSummary } from "./FilterSummary"
import { Toolbar } from "./Toolbar"
import { fakeBoard, fakeData, fakeItem, renderBoard } from "./boardFake"

describe("Toolbar", () => {
    it("switches the layout in the top bar and marks the chosen one", async () => {
        const setLayout = vi.fn()
        const views = document.body.appendChild(document.createElement("div"))
        views.id = "page-views"
        renderBoard(<Toolbar />, fakeBoard({ layout: "list", setLayout }))
        expect(screen.getByRole("button", { name: "List" }).getAttribute("aria-pressed")).toBe(
            "true",
        )
        fireEvent.click(screen.getByRole("button", { name: "Timeline" }))
        expect(setLayout).toHaveBeenCalledWith("timeline")
        await userEvent.click(screen.getByRole("button", { name: "More views" }))
        await userEvent.click(await screen.findByText("Calendar"))
        expect(setLayout).toHaveBeenCalledWith("calendar")
        views.remove()
    })

    it("searches as the person types", () => {
        const board = fakeBoard()
        const setSearch = vi.fn()
        renderBoard(<Toolbar />, { ...board, filters: { ...board.filters, setSearch } })
        fireEvent.change(screen.getByRole("searchbox", { name: "Search items" }), {
            target: { value: "plan" },
        })
        expect(setSearch).toHaveBeenCalledWith("plan")
    })

    it("shows the label and assignee filters as the app's pickers, not selects", () => {
        const people = [{ id: "p1", name: "Ann", assignable: true }]
        renderBoard(<Toolbar />, fakeBoard({ data: fakeData({ people } as never) }))
        fireEvent.click(screen.getByRole("button", { name: "Filter" }))
        expect(screen.queryAllByRole("combobox", { hidden: true })).toHaveLength(0)
        const label = screen.getByRole("button", { name: "Label", hidden: true })
        expect(label.textContent).toBe("All labels")
        expect(screen.getByRole("button", { name: "Assignee", hidden: true })).toBeTruthy()
    })

    it("offers the column editor while items are grouped by status", () => {
        renderBoard(<Toolbar />)
        expect(screen.getByRole("button", { name: "Columns" })).toBeTruthy()
        renderBoard(<Toolbar />, fakeBoard({}, { group: "priority" }))
        expect(screen.getAllByRole("button", { name: "Columns" })).toHaveLength(1)
    })
})

describe("FilterSummary", () => {
    const items = [fakeItem(1, { labelIds: ["bug"] }), fakeItem(2)]

    it("is not there while nothing is filtered", () => {
        const { container } = renderBoard(
            <FilterSummary />,
            fakeBoard({ data: fakeData({ items }) }),
        )
        expect(container.textContent).toBe("")
    })

    it("counts what matches, names the filter and clears it", () => {
        const resetFilters = vi.fn()
        renderBoard(
            <FilterSummary />,
            fakeBoard({ data: fakeData({ items }), resetFilters }, { label: "bug" }),
        )
        expect(screen.getByText("1 item match")).toBeTruthy()
        expect(screen.getByText("Bug")).toBeTruthy()
        fireEvent.click(screen.getByRole("button", { name: "Show all items" }))
        expect(resetFilters).toHaveBeenCalled()
    })
})
