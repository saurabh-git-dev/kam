import { screen, waitFor } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { afterEach, describe, expect, it, vi } from "vitest"
import { itemsApi } from "../../../../shared/api/hooks/items"
import { Properties } from "./Properties"
import { detailOf, renderPanel } from "./testing"

afterEach(() => vi.restoreAllMocks())

const planned = {
    items: [
        {
            id: "i1",
            number: 7,
            cycleId: "c1",
            moduleId: null,
            parentId: null,
            archivedAt: null,
            title: "Fix the sign-in page",
        },
    ] as never,
    cycles: [{ id: "c1", name: "December", startsOn: "2026-12-01", endsOn: "2026-12-31" }],
    modules: [{ id: "m1", name: "Sign-in" }],
}

describe("The properties of an open item", () => {
    it("sets the priority as a change of this one item", async () => {
        const bulk = vi.spyOn(itemsApi, "bulkEditProperties").mockResolvedValue(undefined as never)
        renderPanel(<Properties />)
        await userEvent.click(screen.getByRole("button", { name: "Priority" }))
        await userEvent.click(screen.getByRole("option", { name: "Urgent", hidden: true }))
        await waitFor(() =>
            expect(bulk).toHaveBeenCalledWith({
                key: "ATL",
                body: { itemIds: ["i1"], priority: "urgent" },
            }),
        )
    })

    it("puts the dates behind one button and edits them in its popover", async () => {
        renderPanel(<Properties />, {
            detail: detailOf({}, { startDate: "2026-12-01", dueDate: "2026-12-24" }),
        })
        const dates = screen.getByRole("button", { name: "Edit dates" })
        expect(dates.textContent).toMatch(/1.* → .*24/)
        expect(screen.queryByLabelText("Start date")).toBeNull()
        await userEvent.click(dates)
        const start = (await screen.findByLabelText("Start date")) as HTMLInputElement
        expect(start.value).toBe("2026-12-01")
        expect(start.max).toBe("2026-12-24")
        expect((screen.getByLabelText("Due date") as HTMLInputElement).max).toBe("2199-12-31")
    })

    it("says what is missing of the dates, and None for nobody assigned", () => {
        renderPanel(<Properties />, {
            detail: detailOf({}, { dueDate: "2026-12-24" }),
        })
        const dates = screen.getByRole("button", { name: "Edit dates" })
        expect(dates.textContent).toMatch(/^No start → .*24/)
        expect(screen.getByRole("button", { name: "Edit assignees" }).textContent).toBe("None")
    })

    it("says there are no labels to someone who may only read", () => {
        renderPanel(<Properties />, { canEdit: false, busy: true })
        expect(screen.getByRole("button", { name: "Edit labels" }).textContent).toBe("None")
        expect(
            (screen.getByRole("button", { name: "Priority" }) as HTMLButtonElement).disabled,
        ).toBe(true)
    })

    it("shows the cycle and offers to pick a module", async () => {
        const plan = vi.spyOn(itemsApi, "planItem").mockResolvedValue(undefined as never)
        renderPanel(<Properties />, planned)
        expect(screen.getByRole("button", { name: "Cycle" }).textContent).toBe("December")
        expect(screen.getByRole("link", { name: "Open December" })).toBeTruthy()
        const pick = screen.getByRole("button", { name: "Module" })
        expect(pick.textContent).toBe("None")
        await userEvent.click(pick)
        await userEvent.click(screen.getByRole("option", { name: "Sign-in", hidden: true }))
        await waitFor(() =>
            expect(plan).toHaveBeenCalledWith({
                key: "ATL",
                item: "i1",
                body: { moduleId: "m1", cycleId: "c1" },
            }),
        )
    })
})
