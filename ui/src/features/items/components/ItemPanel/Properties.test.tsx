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
        renderPanel(<Properties compact={false} />)
        await userEvent.click(screen.getByRole("button", { name: "Priority" }))
        await userEvent.click(screen.getByRole("button", { name: "Urgent", hidden: true }))
        await waitFor(() =>
            expect(bulk).toHaveBeenCalledWith({
                key: "ATL",
                body: { itemIds: ["i1"], priority: "urgent" },
            }),
        )
    })

    it("names each property in the full view and shows the dates as fields", () => {
        renderPanel(<Properties compact={false} />, {
            detail: detailOf({}, { startDate: "2026-12-01", dueDate: "2026-12-24" }),
        })
        expect(screen.getByText("Status")).toBeTruthy()
        expect((screen.getByLabelText("Start date") as HTMLInputElement).value).toBe("2026-12-01")
        expect((screen.getByLabelText("Due date") as HTMLInputElement).max).toBe("2199-12-31")
        expect((screen.getByLabelText("Start date") as HTMLInputElement).max).toBe("2026-12-24")
        expect(screen.queryByRole("button", { name: "Edit dates" })).toBeNull()
        expect(screen.getByRole("button", { name: "Edit assignees" }).textContent).toContain(
            "Unassigned",
        )
    })

    it("puts the dates behind one button in the compact view", () => {
        renderPanel(<Properties compact />, {
            detail: detailOf({}, { dueDate: "2026-12-24" }),
        })
        const dates = screen.getByRole("button", { name: "Edit dates" })
        expect(dates.textContent).toMatch(/^Start → .*24/)
        expect(screen.getByRole("button", { name: "Edit assignees" }).textContent).toBe("Assignees")
    })

    it("says there are no labels to someone who may only read", () => {
        renderPanel(<Properties compact={false} />, { canEdit: false, busy: true })
        expect(screen.getByRole("button", { name: "Edit labels" }).textContent).toBe("None")
        expect(
            (screen.getByRole("button", { name: "Priority" }) as HTMLButtonElement).disabled,
        ).toBe(true)
    })

    it("shows the cycle and offers to pick a module", async () => {
        const plan = vi.spyOn(itemsApi, "planItem").mockResolvedValue(undefined as never)
        renderPanel(<Properties compact={false} />, planned)
        expect(screen.getByRole("link", { name: "December" })).toBeTruthy()
        const pick = screen.getByRole("button", { name: "Module" })
        expect(pick.textContent).toBe("Unassigned")
        await userEvent.click(pick)
        await userEvent.click(screen.getByRole("button", { name: "Sign-in", hidden: true }))
        await waitFor(() =>
            expect(plan).toHaveBeenCalledWith({
                key: "ATL",
                item: "i1",
                body: { moduleId: "m1", cycleId: "c1" },
            }),
        )
    })
})
