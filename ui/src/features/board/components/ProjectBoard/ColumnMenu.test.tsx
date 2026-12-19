import { screen } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { expect, it, vi } from "vitest"
import type { Board } from "../../hooks/useBoardData"
import { Lanes } from "./Lanes"
import { fakeBoard, fakeData, fakeItem, renderBoard } from "./boardFake"

// The menu's rows are found by their text: the menu is still opening while the test reads it.
// The menu scrolls its highlighted row into view, which jsdom doesn't do.
Element.prototype.scrollIntoView = () => {}

const states = [
    { id: "todo", name: "Todo", stateGroup: "unstarted" },
    { id: "doing", name: "In Progress", stateGroup: "started" },
    { id: "review", name: "In Review", stateGroup: "started" },
] as unknown as Board["states"]
const columns = [
    { id: "t", name: "Todo", states: ["todo"] },
    { id: "p", name: "In Progress", states: ["doing", "review"] },
]

it("sorts one column by status, keeps the view's own columns", async () => {
    const arrange = vi.fn()
    const items = [fakeItem(1, { stateId: "review" }), fakeItem(2, { stateId: "doing" })]
    renderBoard(<Lanes />, fakeBoard({ data: fakeData({ states, items }), arrange }, { columns }))
    // Every card in a column of several statuses says its status.
    expect(screen.getByText("In Review")).toBeTruthy()
    await userEvent.click(screen.getByRole("button", { name: "Menu of In Progress" }))
    await userEvent.click(await screen.findByText("Status"))
    expect(arrange).toHaveBeenCalledWith({
        group: "state",
        columns: [
            expect.objectContaining({ id: "t", sort: undefined }),
            expect.objectContaining({ id: "p", states: ["doing", "review"], sort: "status" }),
        ],
    })
})

it("offers sorting by status only in a column of several statuses", async () => {
    renderBoard(<Lanes />, fakeBoard({ data: fakeData({ states }) }, { columns }))
    await userEvent.click(screen.getByRole("button", { name: "Menu of Todo" }))
    expect(await screen.findByText("Priority")).toBeTruthy()
    expect(screen.queryByText("Status")).toBeNull()
})
