import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { fireEvent, render, screen, waitFor, within } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import type { ReactNode } from "react"
import { afterEach, describe, expect, it, vi } from "vitest"
import { projectsApi } from "../../../../shared/api/hooks/projects"
import { WorkflowSettings } from "."

const states = [
    {
        id: "s1",
        name: "Backlog",
        stateGroup: "backlog",
        position: 0,
        icon: "backlog",
        color: "#64748b",
    },
    {
        id: "s2",
        name: "Doing",
        stateGroup: "started",
        position: 1,
        icon: "progress",
        color: "#2563eb",
    },
]
const field = {
    id: "f1",
    name: "Effort",
    kind: "number",
    hint: "",
    position: 0,
    archived: false,
    used: 3,
    options: [],
}

function board(change: object = {}) {
    return vi.spyOn(projectsApi, "board").mockResolvedValue({
        states,
        labels: [],
        fields: [field, { ...field, id: "f2", name: "Old", archived: true, used: 1 }],
        blockedRule: "warn",
        canManage: true,
        usage: { states: { s1: 2, s2: 0 }, labels: {} },
        ...change,
    } as never)
}

function show(node: ReactNode) {
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
    return render(<QueryClientProvider client={client}>{node}</QueryClientProvider>)
}

afterEach(() => vi.restoreAllMocks())

describe("The statuses of a project", () => {
    it("lists them with their group and use, and keeps the last Backlog status", async () => {
        board()
        show(<WorkflowSettings workspace="kam" projectKey="ATL" part="statuses" />)
        expect(await screen.findByText("Backlog · 2 items")).toBeTruthy()
        const remove = screen.getByRole("button", { name: "Delete Backlog" }) as HTMLButtonElement
        expect(remove.disabled).toBe(true)
        expect(screen.getByRole("button", { name: "Move Backlog up" })).toHaveProperty(
            "disabled",
            true,
        )
    })

    it("moves a status down by saving the new order", async () => {
        board()
        const save = vi.spyOn(projectsApi, "updateStates").mockResolvedValue(undefined as never)
        show(<WorkflowSettings workspace="kam" projectKey="ATL" part="statuses" />)
        await userEvent.click(await screen.findByRole("button", { name: "Move Backlog down" }))
        await waitFor(() => expect(save).toHaveBeenCalledTimes(2))
        expect(save).toHaveBeenCalledWith({
            key: "ATL",
            id: "s2",
            body: { name: "Doing", position: 0, aliases: undefined },
        })
    })

    it("offers no changes to someone who is not a project admin", async () => {
        board({ canManage: false })
        show(<WorkflowSettings workspace="kam" projectKey="ATL" part="statuses" />)
        expect(await screen.findByText("Only project admins can change these.")).toBeTruthy()
        expect(screen.queryByRole("button", { name: /New status/ })).toBeNull()
        expect(screen.queryByRole("button", { name: "Edit Doing" })).toBeNull()
    })
})

describe("The fields of a project", () => {
    it("keeps archived fields behind a closed section until it is opened", async () => {
        board()
        show(<WorkflowSettings workspace="kam" projectKey="ATL" part="fields" />)
        expect(await screen.findByText("Effort")).toBeTruthy()
        expect(screen.queryByText("Old")).toBeNull()
        await userEvent.click(screen.getByRole("button", { name: "Archived fields (1)" }))
        const archived = screen.getByText("Old").closest("li")!
        expect(within(archived).getByRole("button", { name: "Restore" })).toBeTruthy()
    })

    it("creates a field from the dialog", async () => {
        board()
        const add = vi.spyOn(projectsApi, "addField").mockResolvedValue(undefined as never)
        show(<WorkflowSettings workspace="kam" projectKey="ATL" part="fields" />)
        await userEvent.click(await screen.findByRole("button", { name: /New field/ }))
        const name = screen.getByLabelText("Name")
        // The dialog counts as hidden in jsdom, so the typing is set directly.
        fireEvent.change(name, { target: { value: "Size" } })
        fireEvent.submit(name.closest("form")!)
        await waitFor(() =>
            expect(add).toHaveBeenCalledWith({
                key: "ATL",
                body: { name: "Size", hint: "", kind: "text", options: undefined },
            }),
        )
    })
})
