import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { fireEvent, render, screen, waitFor } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"
import { projectsApi } from "../../../../shared/api/hooks/projects"
import type { Item } from "../../../items/boardDisplay"
import { Plans } from "."
import { addTopBarPlaces } from "../../../../shared/components/TopBarSlot.testing"

const states = [
    { id: "todo", name: "Todo", stateGroup: "unstarted" },
    { id: "done", name: "Done", stateGroup: "completed" },
]
const item = (id: string, stateId: string, moduleId: string | null) =>
    ({
        id,
        number: Number(id),
        title: "Item " + id,
        stateId,
        moduleId,
        cycleId: null,
        priority: "none",
        assigneeIds: [],
        archivedAt: null,
    }) as unknown as Item

function show(canEdit = true) {
    const client = new QueryClient()
    render(
        <QueryClientProvider client={client}>
            <Plans
                kind="module"
                plans={[
                    { id: "m1", name: "Sign-in" },
                    { id: "m2", name: "Billing" },
                ]}
                items={[item("1", "todo", "m1"), item("2", "done", "m2"), item("3", "todo", null)]}
                states={states}
                people={[]}
                workspace="acme"
                projectKey="ATL"
                canEdit={canEdit}
                openItem={vi.fn()}
            />
        </QueryClientProvider>,
    )
}

beforeEach(addTopBarPlaces)
afterEach(() => vi.restoreAllMocks())

describe("The modules of a project", () => {
    it("sorts modules into active and completed by their work", async () => {
        show()
        expect(screen.getByRole("button", { name: /Active 1/ })).toBeTruthy()
        expect(screen.getByRole("listitem", { name: "Sign-in" })).toBeTruthy()
        await userEvent.click(screen.getByRole("button", { name: /Completed 1/ }))
        expect(screen.getByRole("listitem", { name: "Billing" })).toBeTruthy()
        expect(
            screen
                .getByRole("progressbar", { name: "Billing progress" })
                .getAttribute("aria-valuenow"),
        ).toBe("100")
    })

    it("takes an item out of the module that is open", async () => {
        const unlink = vi.spyOn(projectsApi, "setModuleItems").mockResolvedValue(undefined as never)
        show()
        await userEvent.click(screen.getByRole("button", { name: "Remove Item 1 from module" }))
        expect(unlink.mock.calls[0][0]).toMatchObject({
            key: "ATL",
            module: "m1",
            body: { itemIds: ["1"], linked: false },
        })
    })

    it("adds a module by its name", async () => {
        const add = vi.spyOn(projectsApi, "addModule").mockResolvedValue(undefined as never)
        show()
        await userEvent.click(screen.getByRole("button", { name: "New module" }))
        const name = await screen.findByRole("textbox", { name: "Name", hidden: true })
        fireEvent.change(name, { target: { value: "Search" } })
        fireEvent.submit(name.closest("form")!)
        await waitFor(() =>
            expect(add.mock.calls[0][0]).toEqual({ key: "ATL", body: { name: "Search" } }),
        )
    })

    it("offers no changes to someone who only reads", () => {
        show(false)
        expect(screen.queryByRole("button", { name: "New module" })).toBeNull()
        expect(screen.queryByRole("button", { name: /Remove Item 1/ })).toBeNull()
    })
})
