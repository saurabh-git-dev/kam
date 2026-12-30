import { fireEvent, screen } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { beforeEach, describe, expect, it, vi } from "vitest"
import type { BoardWrite } from "../../hooks/useBoardMoves"
import { fakeBoard, fakeData, fakeItem, renderBoard } from "./boardFake"

const api = vi.hoisted(() => ({
    bulkMove: vi.fn(() => Promise.resolve()),
    archiveItems: vi.fn(() => Promise.resolve()),
    bulkEditProperties: vi.fn(() => Promise.resolve()),
    planItem: vi.fn(() => Promise.resolve()),
}))
vi.mock("../../../../shared/api/hooks/items", () => ({ itemsApi: api }))
vi.mock("../../../items/BlockedQuestion", () => ({
    sendMove: (send: (anyway?: true) => Promise<unknown>) => send(),
}))
const { SelectionBar } = await import("./SelectionBar")

Element.prototype.scrollIntoView = () => {}
const items = [
    fakeItem(1, { priority: "high" }),
    fakeItem(2, { priority: "low" }),
    fakeItem(3, { stateId: "done", priority: "high" }),
]

function setup(selected: string[], canEdit = true) {
    const setSelection = vi.fn()
    const write = {
        isPending: false,
        error: null,
        mutate: vi.fn(async (run: () => Promise<unknown>, then?: { onSuccess?: () => void }) => {
            await run()
            then?.onSuccess?.()
        }),
    } as unknown as BoardWrite
    const board = fakeBoard({
        data: fakeData({ items, canEdit }),
        selection: new Set(selected),
        selecting: selected.length > 0,
        setSelection,
        write,
    })
    renderBoard(<SelectionBar />, { ...board, view: { ...board.view, visibleItems: items } })
    return { setSelection }
}

describe("SelectionBar", () => {
    beforeEach(() => vi.clearAllMocks())

    it("counts the selected items and shows Mixed where they differ", () => {
        setup(["i1", "i2"])
        expect(screen.getByRole("status").textContent).toBe("2 selected")
        expect(screen.getByRole("button", { name: "Priority: Mixed" })).toBeTruthy()
        expect(screen.getByRole("button", { name: /^Status: / }).textContent).not.toContain("Mixed")
    })

    it("shows the shared value when every item has it", () => {
        setup(["i1", "i3"])
        expect(screen.getByRole("button", { name: "Priority: High" })).toBeTruthy()
        expect(screen.getByRole("button", { name: "Status: Mixed" })).toBeTruthy()
    })

    it("moves the selected items and offers to undo", async () => {
        setup(["i1", "i2"])
        await userEvent.click(screen.getByRole("button", { name: /^Status: / }))
        await userEvent.click(await screen.findByText("Done"))
        expect(api.bulkMove).toHaveBeenCalledWith({
            key: "ATL",
            body: { itemIds: ["i1", "i2"], stateId: "done", anyway: undefined },
        })
        fireEvent.click(await screen.findByRole("button", { name: "Undo" }))
        expect(api.bulkMove).toHaveBeenCalledTimes(2)
    })

    it("clears the selection", () => {
        const { setSelection } = setup(["i1"])
        fireEvent.click(screen.getByRole("button", { name: "Clear selection" }))
        expect(setSelection).toHaveBeenCalledWith(null)
    })

    it("is not there without a selection or the right to edit", () => {
        setup([])
        expect(screen.queryByRole("region", { name: "Selected items" })).toBeNull()
    })

    it("is not there for someone who may not edit", () => {
        setup(["i1"], false)
        expect(screen.queryByRole("region", { name: "Selected items" })).toBeNull()
    })
})
