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

/** An item change; the entry's id is the change's, and it groups by its item. */
const notice = (id: string, field: string, extra: Record<string, unknown> = {}) => {
    const { itemId = "i" + id, seen = false, ...detail } = extra
    return {
        id: Number(id),
        kind: "item",
        at: new Date().toISOString(),
        seen,
        title: "ATL-" + id + " Item " + id,
        text: "Ada changed it",
        link: "/projects/ATL?item=ATL-" + id,
        project: "ATL",
        group: itemId,
        detail: {
            activityId: Number(id),
            itemId,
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
            mentioned: false,
            ...detail,
        },
    }
}

function show(rows: object[], next = "", unread = 1, address = "/inbox") {
    vi.spyOn(inboxApi, "entries").mockResolvedValue({ items: rows, next } as never)
    vi.spyOn(inboxApi, "unread").mockResolvedValue({ unread } as never)
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
    const router = createRouter({
        routeTree: createRootRoute({ component: () => <InboxFeed workspace="acme" /> }),
        history: createMemoryHistory({ initialEntries: [address] }),
    })
    render(
        <QueryClientProvider client={client}>
            <RouterProvider router={router} />
        </QueryClientProvider>,
    )
    return router
}

afterEach(() => vi.restoreAllMocks())

describe("The inbox", () => {
    it("opens on Unread, without a count, and keeps All in the address", async () => {
        const router = show([notice("1", "comment", { newValue: "Looks good" })], "", 7)
        expect(await screen.findByText("Item 1")).toBeTruthy()
        const inbox = vi.mocked(inboxApi.entries)
        expect(inbox).toHaveBeenLastCalledWith({ unread: "1" }, expect.anything())
        expect(
            screen.getAllByRole("button", { name: /^(Unread|All)$/ }).map((tab) => tab.textContent),
        ).toEqual(["Unread", "All"])
        for (const gone of ["Mentions", "Assignments", "Comments"])
            expect(screen.queryByRole("button", { name: gone })).toBeNull()
        expect(screen.queryByText("7")).toBeNull()
        await userEvent.click(screen.getByRole("button", { name: "All" }))
        await waitFor(() => expect(inbox).toHaveBeenLastCalledWith({}, expect.anything()))
        expect(router.state.location.searchStr).toBe("?show=all")
    })

    it("opens on All when the address asks for it", async () => {
        show([notice("1", "comment")], "", 1, "/inbox?show=all")
        expect(await screen.findByText("Item 1")).toBeTruthy()
        expect(vi.mocked(inboxApi.entries)).toHaveBeenLastCalledWith({}, expect.anything())
    })

    it("says when nothing is unread, with the way to all of them", async () => {
        show([], "", 0)
        expect(await screen.findByText("You’re all caught up")).toBeTruthy()
        await userEvent.click(screen.getByRole("button", { name: "Show all" }))
        await waitFor(() =>
            expect(vi.mocked(inboxApi.entries)).toHaveBeenLastCalledWith({}, expect.anything()),
        )
    })

    it("says when the search matches nothing", async () => {
        show([notice("1", "comment"), notice("2", "assignee", { newValue: "Ada", seen: true })])
        expect(await screen.findByText("Item 2")).toBeTruthy()
        fireEvent.change(screen.getByLabelText("Search inbox"), { target: { value: "nothing" } })
        expect(screen.getByText("No matching notifications")).toBeTruthy()
        expect(screen.queryByRole("button", { name: "Load older notifications" })).toBeNull()
        await userEvent.click(screen.getByRole("button", { name: "Show all" }))
        expect(screen.getByText("Item 2")).toBeTruthy()
    })

    it("loads older notifications", async () => {
        show([notice("9", "comment")], "older")
        await screen.findByText("Item 9")
        const inbox = vi.mocked(inboxApi.entries)
        inbox.mockResolvedValueOnce({ items: [notice("3", "comment")], next: "" } as never)
        await userEvent.click(screen.getByRole("button", { name: "Load older notifications" }))
        expect(await screen.findByText("Item 3")).toBeTruthy()
        expect(inbox).toHaveBeenCalledWith({ cursor: "older", unread: "1" }, expect.anything())
        expect(screen.queryByRole("button", { name: "Load older notifications" })).toBeNull()
    })

    it("marks all as read, also what is not loaded", async () => {
        const all = vi.spyOn(inboxApi, "readAllEntries").mockResolvedValue(undefined as never)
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
        const seen = vi.spyOn(inboxApi, "setEntriesSeen").mockResolvedValue(undefined as never)
        show([
            notice("1", "comment", { newValue: "Hi" }),
            notice("2", "comment", { newValue: "Bye" }),
        ])
        await screen.findByText("Item 1")
        fireEvent.change(screen.getByLabelText("Search inbox"), { target: { value: "Item 1" } })
        await userEvent.click(screen.getByRole("button", { name: /Mark these as read/ }))
        await waitFor(() =>
            expect(seen.mock.calls[0][0]).toEqual({ body: { ids: [1], seen: true } }),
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

    it("shows a reminder run with its text, and a kind it does not know by its title and link", async () => {
        show([
            {
                id: 5,
                kind: "reminder",
                at: new Date().toISOString(),
                seen: false,
                title: "Stand-up",
                text: "",
                link: "/reminders",
                project: "",
                group: "",
                detail: { runId: 9, kind: "note", status: "sent", body: "Write the notes" },
            },
            {
                id: 4,
                kind: "poll",
                at: new Date().toISOString(),
                seen: true,
                title: "Lunch vote",
                text: "Pizza or soup",
                link: "/polls/1",
                project: "",
                group: "",
                detail: null,
            },
        ])
        expect(await screen.findByText("Write the notes")).toBeTruthy()
        expect(screen.getByRole("link", { name: "Stand-up" }).getAttribute("href")).toBe(
            "/reminders",
        )
        expect(screen.getByText("Pizza or soup")).toBeTruthy()
        expect(screen.getByRole("link", { name: /Lunch vote/ }).getAttribute("href")).toBe(
            "/polls/1",
        )
        expect(screen.getByRole("button", { name: "Mark as unread · Lunch vote" })).toBeTruthy()
    })

    it("marks the entries of one row read together", async () => {
        const seen = vi.spyOn(inboxApi, "setEntriesSeen").mockResolvedValue(undefined as never)
        show([
            notice("3", "comment", { itemId: "i1" }),
            notice("2", "assignee", { itemId: "i1", newValue: "Ada" }),
        ])
        await userEvent.click(await screen.findByRole("button", { name: "Mark as read · ATL-3" }))
        await waitFor(() =>
            expect(seen.mock.calls[0][0]).toEqual({ body: { ids: [3, 2], seen: true } }),
        )
    })
})
