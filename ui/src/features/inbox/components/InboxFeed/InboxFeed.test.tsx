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
import { projectsApi } from "../../../../shared/api/hooks/projects"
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
    runOldValue: "",
    at: new Date().toISOString(),
    seen: false,
    mentioned: false,
    ...extra,
})

function show(rows: object[], next = "", unread = 1) {
    vi.spyOn(inboxApi, "inbox").mockResolvedValue({ items: rows, next } as never)
    vi.spyOn(projectsApi, "unreadCounts").mockResolvedValue({
        projects: [{ key: "ATL", unread, reactions: 0 }],
    } as never)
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
    it("has an All and an Unread tab, and the Unread one asks for unread entries only", async () => {
        show([notice("1", "comment", { newValue: "Looks good" })], "", 7)
        expect(await screen.findByText("Item 1")).toBeTruthy()
        expect(screen.getByRole("button", { name: "All" })).toBeTruthy()
        for (const gone of ["Mentions", "Assignments", "Comments"])
            expect(screen.queryByRole("button", { name: gone })).toBeNull()
        expect(await screen.findByText("7")).toBeTruthy()
        const inbox = vi.mocked(inboxApi.inbox)
        await userEvent.click(screen.getByRole("button", { name: /Unread/ }))
        await waitFor(() =>
            expect(inbox).toHaveBeenLastCalledWith({ unread: "1" }, expect.anything()),
        )
    })

    it("says when the search matches nothing", async () => {
        show([notice("1", "comment"), notice("2", "assignee", { newValue: "Ada", seen: true })])
        expect(await screen.findByText("Item 2")).toBeTruthy()
        fireEvent.change(screen.getByLabelText("Search inbox"), { target: { value: "nothing" } })
        expect(screen.getByText("No matching notifications")).toBeTruthy()
        await userEvent.click(screen.getByRole("button", { name: "Show all notifications" }))
        expect(screen.getByText("Item 2")).toBeTruthy()
    })

    it("loads older notifications", async () => {
        show([notice("9", "comment")], "older")
        await screen.findByText("Item 9")
        const inbox = vi.mocked(inboxApi.inbox)
        inbox.mockResolvedValueOnce({ items: [notice("3", "comment")], next: "" } as never)
        await userEvent.click(screen.getByRole("button", { name: "Load older notifications" }))
        expect(await screen.findByText("Item 3")).toBeTruthy()
        expect(inbox).toHaveBeenCalledWith({ cursor: "older" }, expect.anything())
        expect(screen.queryByRole("button", { name: "Load older notifications" })).toBeNull()
    })

    it("marks all as read, also what is not loaded", async () => {
        const all = vi.spyOn(inboxApi, "readAllInbox").mockResolvedValue(undefined as never)
        show([notice("1", "comment", { newValue: "Hi" })])
        await screen.findByText("Item 1")
        await waitFor(() =>
            expect(
                screen.getByRole("button", { name: /Mark all as read/ }).hasAttribute("disabled"),
            ).toBe(false),
        )
        await userEvent.click(screen.getByRole("button", { name: /Mark all as read/ }))
        await waitFor(() => expect(all).toHaveBeenCalled())
    })

    it("marks what a search shows as read", async () => {
        const seen = vi.spyOn(inboxApi, "setInboxSeen").mockResolvedValue(undefined as never)
        show([
            notice("1", "comment", { newValue: "Hi" }),
            notice("2", "comment", { newValue: "Bye" }),
        ])
        await screen.findByText("Item 1")
        fireEvent.change(screen.getByLabelText("Search inbox"), { target: { value: "Item 1" } })
        await userEvent.click(screen.getByRole("button", { name: /Mark visible as read/ }))
        await waitFor(() =>
            expect(seen.mock.calls[0][0]).toEqual({ body: { ids: ["1"], seen: true } }),
        )
    })

    it("tells of a run of changes in the group's line, and of each change below it", async () => {
        show([
            notice("3", "due date", {
                itemId: "i1",
                oldValue: "Feb 2",
                newValue: "Feb 3",
                runOldValue: "Feb 1",
            }),
            notice("2", "due date", {
                itemId: "i1",
                oldValue: "Feb 1",
                newValue: "Feb 2",
                runOldValue: "Feb 1",
            }),
        ])
        await screen.findByText("Item 3")
        expect(screen.getAllByText("Feb 1")).toHaveLength(2)
        expect(screen.getAllByText("Feb 3")).toHaveLength(1)
        expect(screen.getByText("1 earlier update")).toBeTruthy()
    })
})
