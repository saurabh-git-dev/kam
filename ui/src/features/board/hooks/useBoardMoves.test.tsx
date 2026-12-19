import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { act, renderHook } from "@testing-library/react"
import type { ReactNode } from "react"
import { beforeEach, describe, expect, it, vi } from "vitest"
import { readDisplay, type Column, type Item } from "../../items/boardDisplay"
import type { BoardWrite } from "./useBoardMoves"

const api = vi.hoisted(() => ({
    placeItem: vi.fn(),
    moveItem: vi.fn(),
    setLabel: vi.fn(),
    setItemAssignee: vi.fn(),
    bulkEditProperties: vi.fn(),
    editItem: vi.fn(),
}))
vi.mock("../../../shared/api/hooks/items", () => ({ itemsApi: api }))
vi.mock("../../items/BlockedWork", () => ({
    sendMove: (send: (anyway?: true) => Promise<unknown>) => send(),
}))
const { useBoardMoves } = await import("./useBoardMoves")

const card = { id: "a", stateId: "todo", labelIds: ["bug"], assigneeIds: [] } as unknown as Item
const todo = { id: "todo", name: "Todo" }
const done = { id: "done", name: "Done" }

function render(display: object, canEdit = true) {
    // Runs each change at once, and then what should follow it.
    const write = {
        isPending: false,
        mutate: vi.fn((run: () => unknown, then?: { onSuccess?: () => void }) => {
            run()
            then?.onSuccess?.()
        }),
    } as unknown as BoardWrite
    const client = new QueryClient()
    const wrapper = ({ children }: { children: ReactNode }) => (
        <QueryClientProvider client={client}>{children}</QueryClientProvider>
    )
    const { result } = renderHook(
        () =>
            useBoardMoves({
                projectKey: "ATL",
                boardKey: ["board"],
                items: [card],
                canEdit,
                display: readDisplay(JSON.stringify(display)),
                write,
                selecting: false,
            }),
        { wrapper },
    )
    return result
}
const setup = (display: object, canEdit = true) => render(display, canEdit).current

describe("useBoardMoves", () => {
    beforeEach(() => vi.clearAllMocks())

    it("moves a card dropped on another status", () => {
        const column = {
            id: "done",
            name: "Done",
            value: "done",
            items: [],
            states: [done],
        } as Column
        setup({ sort: "due" }).drop("a", "todo", column)
        expect(api.moveItem).toHaveBeenCalledWith({
            key: "ATL",
            item: "a",
            body: { stateId: "done", anyway: undefined },
        })
        expect(api.placeItem).not.toHaveBeenCalled()
    })

    it("in a column of several statuses, takes the status the dialog answered", () => {
        const review = { id: "review", name: "In Review" }
        const column = {
            id: "progress",
            name: "In Progress",
            value: "progress",
            items: [],
            states: [done, review],
            sort: "priority",
        } as Column
        setup({ sort: "manual" }).drop("a", "todo", column, undefined, "review")
        expect(api.moveItem).toHaveBeenCalledWith({
            key: "ATL",
            item: "a",
            body: { stateId: "review", anyway: undefined },
        })
        // A sorted column changes only the status, even when the view is in manual order.
        expect(api.placeItem).not.toHaveBeenCalled()
    })

    it("asks which status when a card lands in a column of several with no default", () => {
        const review = { id: "review", name: "In Review" }
        const column = {
            id: "progress",
            name: "In Progress",
            value: "progress",
            items: [],
            states: [done, review],
        } as unknown as Column
        const result = render({ sort: "priority" })
        act(() => result.current.drop("a", "todo", column))
        expect(api.moveItem).not.toHaveBeenCalled()
        expect(result.current.asking).toMatchObject({ id: "a", from: "todo" })
        act(() => result.current.answer("review"))
        expect(api.moveItem).toHaveBeenCalledWith({
            key: "ATL",
            item: "a",
            body: { stateId: "review", anyway: undefined },
        })
        expect(result.current.asking).toBeNull()
    })

    it("takes the column's default when dropped in from elsewhere, without asking", () => {
        const review = { id: "review", name: "In Review" }
        const column = {
            id: "progress",
            name: "In Progress",
            value: "progress",
            items: [],
            states: [done, review],
            viewColumn: {
                id: "progress",
                name: "In Progress",
                states: ["done", "review"],
                defaultState: "review",
            },
        } as unknown as Column
        const result = render({ sort: "priority" })
        act(() => result.current.drop("a", "todo", column))
        expect(result.current.asking).toBeNull()
        expect(api.moveItem).toHaveBeenCalledWith({
            key: "ATL",
            item: "a",
            body: { stateId: "review", anyway: undefined },
        })
    })

    it("keeps a card's status when it moves within a column that has a default", () => {
        const column = {
            id: "working",
            name: "Working",
            value: "working",
            items: [],
            states: [todo, done],
            viewColumn: {
                id: "working",
                name: "Working",
                states: ["todo", "done"],
                defaultState: "done",
            },
        } as unknown as Column
        setup({ sort: "priority" }).drop("a", "working", column)
        expect(api.moveItem).not.toHaveBeenCalled()
    })

    it("places a card in manual order, in its new status at once", () => {
        const column = {
            id: "done",
            name: "Done",
            value: "done",
            items: [],
            states: [done],
        } as Column
        setup({ sort: "manual" }).drop("a", "todo", column, "b")
        expect(api.placeItem).toHaveBeenCalledWith({
            key: "ATL",
            item: "a",
            body: { stateId: "done", beforeId: "b", anyway: undefined },
        })
        expect(api.moveItem).not.toHaveBeenCalled()
    })

    it("swaps the label of a card dragged between label groups", () => {
        const column = { id: "l-ui", value: "ui", items: [] } as unknown as Column
        setup({ group: "label", sort: "due" }).drop("a", "bug", column)
        expect(api.setLabel.mock.calls.map(([call]) => call.body)).toEqual([
            { labelId: "ui", selected: true },
            { labelId: "bug", selected: false },
        ])
    })

    it("changes nothing for someone who may not edit", () => {
        const column = {
            id: "todo",
            name: "Todo",
            value: "todo",
            items: [],
            states: [todo],
        } as Column
        setup({ sort: "manual" }, false).drop("a", "todo", column)
        expect(api.placeItem).not.toHaveBeenCalled()
    })
})
