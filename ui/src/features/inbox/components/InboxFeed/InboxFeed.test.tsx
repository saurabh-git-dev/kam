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
import { inboxApi } from "../../../../shared/api/hooks/inbox"
import { InboxFeed } from "."

vi.mock("../../RootNotices", () => ({ RootNotices: () => null }))

const notice = (id: string, field: string, extra: object = {}) => ({
    activityId: id,
    itemId: "i" + id,
    projectKey: "ATL",
    projectName: "kam",
    number: Number(id),
    title: "Item " + id,
    actorId: "u1",
    actorName: "Ada",
    field,
    oldValue: "",
    newValue: "",
    at: new Date().toISOString(),
    seen: false,
    mentioned: false,
    ...extra,
})

function show(rows: object[]) {
    vi.spyOn(inboxApi, "inbox").mockResolvedValue({ items: rows } as never)
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
    const router = createRouter({
        routeTree: createRootRoute({ component: () => <InboxFeed workspace="acme" /> }),
        history: createMemoryHistory(),
    })
    render(
        <QueryClientProvider client={client}>
            <RouterProvider router={router} />
        </QueryClientProvider>,
    )
}

afterEach(() => vi.restoreAllMocks())

describe("The inbox", () => {
    it("filters notices and says when none match", async () => {
        show([
            notice("1", "comment", { newValue: "Looks good", mentioned: true }),
            notice("2", "assignee", { newValue: "Ada", seen: true }),
        ])
        expect(await screen.findByText("Item 1")).toBeTruthy()
        expect(screen.getByText("Item 2")).toBeTruthy()
        await userEvent.click(screen.getByRole("button", { name: "Mentions" }))
        expect(screen.queryByText("Item 2")).toBeNull()
        fireEvent.change(screen.getByLabelText("Search inbox"), { target: { value: "nothing" } })
        expect(screen.getByText("No matching notifications")).toBeTruthy()
        await userEvent.click(screen.getByRole("button", { name: "Show all notifications" }))
        expect(screen.getByText("Item 2")).toBeTruthy()
    })

    it("marks what shows as read", async () => {
        const seen = vi.spyOn(inboxApi, "setInboxSeen").mockResolvedValue(undefined as never)
        show([notice("1", "comment", { newValue: "Hi" })])
        await screen.findByText("Item 1")
        await userEvent.click(screen.getByRole("button", { name: /Mark visible as read/ }))
        await waitFor(() =>
            expect(seen.mock.calls[0][0]).toEqual({ body: { ids: ["1"], seen: true } }),
        )
    })
})
