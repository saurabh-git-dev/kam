import type { Memory } from "@kam/api"
import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import {
    createMemoryHistory,
    createRootRoute,
    createRouter,
    RouterProvider,
} from "@tanstack/react-router"
import { fireEvent, render, screen, waitFor } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { afterEach, describe, expect, it, vi } from "vitest"
import { pilotApi } from "../../../../shared/api/hooks/pilot"
import { setShow } from "../../../../shared/lib/confirm"
import { PilotMemory } from "."

const memory = (change: Partial<Memory> = {}): Memory => ({
    id: "m1",
    text: "Release notes are in British English",
    projects: ["ATL"],
    learned: "Slack, a message",
    link: "https://app.slack.com/archives/C1/p1",
    created: new Date().toISOString(),
    lastUsed: new Date().toISOString(),
    ...change,
})

function show() {
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
    const router = createRouter({
        routeTree: createRootRoute({ component: () => <PilotMemory workspace="acme" /> }),
        history: createMemoryHistory(),
    })
    render(
        <QueryClientProvider client={client}>
            <RouterProvider router={router} />
        </QueryClientProvider>,
    )
}

afterEach(() => {
    vi.restoreAllMocks()
    setShow(undefined)
})

describe("The Memory page", () => {
    it("lists memories with where they were learned, and adds, changes and deletes them", async () => {
        vi.spyOn(pilotApi, "memories").mockResolvedValue({
            on: true,
            mine: true,
            team: true,
            count: 2,
            items: [
                memory(),
                memory({
                    id: "m2",
                    text: "Stand-ups are at nine",
                    projects: [],
                    item: "ATL-4",
                    learned: "A connected app",
                    link: undefined,
                }),
            ],
        })
        const add = vi.spyOn(pilotApi, "addMemory").mockResolvedValue({ id: "m3" })
        const change = vi.spyOn(pilotApi, "changeMemory").mockResolvedValue()
        const remove = vi.spyOn(pilotApi, "removeMemory").mockResolvedValue()
        const turn = vi.spyOn(pilotApi, "switchMemory").mockResolvedValue()
        setShow((_, go) => go())
        show()
        expect(await screen.findByText("Release notes are in British English")).toBeTruthy()
        expect(screen.getByText(/2 memories/)).toBeTruthy()
        expect(screen.getByRole("link", { name: "Slack, a message" })).toBeTruthy()
        expect(screen.getByText(/ATL-4 · A connected app/)).toBeTruthy()

        await userEvent.click(screen.getByRole("button", { name: "Add memory" }))
        fireEvent.change(screen.getByLabelText("What Pilot remembers"), {
            target: { value: "  Ship on Thursdays " },
        })
        fireEvent.click(screen.getByRole("button", { name: "Save", hidden: true }))
        await waitFor(() =>
            expect(add).toHaveBeenCalledWith({ body: { text: "Ship on Thursdays" } }),
        )

        await userEvent.click(screen.getAllByRole("button", { name: "Edit memory" })[1])
        fireEvent.change(screen.getByLabelText("What Pilot remembers"), {
            target: { value: "Stand-ups are at ten" },
        })
        fireEvent.click(screen.getByRole("button", { name: "Save", hidden: true }))
        await waitFor(() =>
            expect(change).toHaveBeenCalledWith({
                memory: "m2",
                body: { text: "Stand-ups are at ten" },
            }),
        )

        await userEvent.click(screen.getAllByRole("button", { name: "Delete memory" })[0])
        await waitFor(() => expect(remove).toHaveBeenCalledWith({ memory: "m1" }))
        await userEvent.click(screen.getByRole("switch"))
        await waitFor(() => expect(turn).toHaveBeenCalledWith({ body: { on: false } }))
    })

    it("says when the team turned memory off", async () => {
        vi.spyOn(pilotApi, "memories").mockResolvedValue({
            on: false,
            mine: true,
            team: false,
            count: 0,
            items: [],
        })
        show()
        expect(await screen.findByText(/turned off for the team/)).toBeTruthy()
        expect(
            screen.getByRole("switch").getAttribute("aria-disabled") ??
                screen.getByRole("switch").hasAttribute("disabled"),
        ).toBeTruthy()
        expect(screen.getByText(/remembers only what you ask it to/)).toBeTruthy()
    })
})
