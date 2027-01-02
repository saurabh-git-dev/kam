import { fireEvent, screen } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { beforeEach, describe, expect, it, vi } from "vitest"
import type { BoardWrite } from "../../hooks/useBoardMoves"
import { fakeBoard, fakeData, fakeItem, renderBoard } from "./boardFake"

const api = vi.hoisted(() => ({
    bulkEditProperties: vi.fn(() => Promise.resolve()),
    setLabel: vi.fn(() => Promise.resolve()),
    editItem: vi.fn(() => Promise.resolve()),
}))
vi.mock("../../../../shared/api/hooks/items", () => ({ itemsApi: api }))
const { InlineAssignees, InlineDates, InlineLabels, InlinePriority } =
    await import("./InlinePickers")

const item = fakeItem(1, { priority: "none", labelIds: [], title: "One", dueDate: "" })
const write = {
    isPending: false,
    mutate: vi.fn((run: () => unknown) => run()),
} as unknown as BoardWrite
const board = (canEdit = true) => fakeBoard({ data: fakeData({ items: [item], canEdit }), write })

const dated = (startDate: string, dueDate: string) =>
    renderBoard(<InlineDates item={{ ...item, startDate, dueDate }} />, board()).container
        .textContent

describe("the pickers on a card", () => {
    beforeEach(() => vi.clearAllMocks())

    it("changes the priority in place, from the crossed-out mark", async () => {
        renderBoard(<InlinePriority item={item} />, board())
        await userEvent.click(screen.getByRole("button", { name: "Priority: No priority" }))
        await userEvent.click(screen.getByRole("option", { name: "High", hidden: true }))
        expect(api.bulkEditProperties).toHaveBeenCalledWith({
            key: "ATL",
            body: { itemIds: ["i1"], priority: "high" },
        })
    })

    it("adds a label from the tag icon, found by its search and shown with the dot of its pill", async () => {
        renderBoard(<InlineLabels item={item} />, board())
        await userEvent.click(screen.getByRole("button", { name: "Labels" }))
        fireEvent.change(screen.getByRole("combobox", { name: "Labels", hidden: true }), {
            target: { value: "bu" },
        })
        const bug = screen.getByRole("option", { name: "Bug", hidden: true })
        expect(bug.querySelector(".rounded-full")).toBeTruthy()
        await userEvent.click(bug)
        expect(api.setLabel).toHaveBeenCalledWith({
            key: "ATL",
            item: "i1",
            body: { labelId: "bug", selected: true },
        })
    })

    it("opens the label picker from a label's pill, as the card's other values do", async () => {
        const labelled = { ...item, labelIds: ["bug"] }
        renderBoard(<InlineLabels item={labelled} />, board())
        await userEvent.click(screen.getAllByText("Bug")[0])
        expect(screen.getByRole("combobox", { name: "Labels", hidden: true })).toBeTruthy()
    })

    it("keeps a row's labels to the first ones and counts the rest", () => {
        const labelled = { ...item, labelIds: ["bug", "feature"] }
        const labels = [
            { id: "bug", name: "Bug", color: "#f00" },
            { id: "feature", name: "Feature", color: "#00f" },
        ]
        renderBoard(
            <InlineLabels item={labelled} most={1} />,
            fakeBoard({
                data: fakeData({ items: [labelled], labels: labels as never, canEdit: true }),
                write,
            }),
        )
        const pills = [...document.querySelectorAll(".rounded-full")].flatMap((one) =>
            one.textContent ? [one.textContent] : [],
        )
        expect(pills).toEqual(["Bug"])
        expect(screen.getByText("+1")).toBeTruthy()
    })

    it("sets the due day and keeps the title and priority", () => {
        renderBoard(<InlineDates item={{ ...item, dueDate: "2027-01-03" }} />, board())
        fireEvent.click(screen.getByRole("button", { name: /^Dates/ }))
        fireEvent.click(screen.getByLabelText("Due date, 2027-01-03"))
        fireEvent.click(screen.getByRole("gridcell", { name: /January 5, 2027/, hidden: true }))
        expect(api.editItem).toHaveBeenCalledWith({
            key: "ATL",
            item: "i1",
            body: expect.objectContaining({
                title: "One",
                priority: "none",
                dueDate: "2027-01-05",
            }),
        })
    })

    it("offers a deleted account only on an item that still has it", async () => {
        const people = [
            { id: "p1", name: "Ana Ray", bot: false, assignable: true },
            { id: "p2", name: "Gone Person", bot: false, assignable: false },
        ]
        const has = fakeItem(2, { assigneeIds: ["p2"] })
        const data = (one: typeof item) =>
            fakeBoard({ data: fakeData({ items: [one], people } as never), write })
        const first = renderBoard(<InlineAssignees item={item} />, data(item))
        await userEvent.click(screen.getByRole("button", { name: "Assign" }))
        expect(screen.queryByRole("option", { name: /^Gone Person/, hidden: true })).toBeNull()
        first.unmount()
        renderBoard(<InlineAssignees item={has} />, data(has))
        await userEvent.click(screen.getByRole("button", { name: "Assignees: Gone Person" }))
        expect(screen.getByRole("option", { name: /^Gone Person/, hidden: true })).toBeTruthy()
    })

    it("reads its dates as start → due, start → or the due day alone", () => {
        expect(dated("2027-01-01", "2027-01-05")).toMatch(/\S → \S/)
        expect(dated("2027-01-01", "")).toMatch(/\S →$/)
        expect(dated("", "2027-01-05")).toMatch(/^[^→]+$/)
    })

    it("can't be changed by someone who only reads", () => {
        renderBoard(<InlinePriority item={item} />, board(false))
        expect(
            (screen.getByRole("button", { name: "Priority: No priority" }) as HTMLButtonElement)
                .disabled,
        ).toBe(true)
    })
})
