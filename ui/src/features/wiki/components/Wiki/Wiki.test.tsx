import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import {
    createMemoryHistory,
    createRootRoute,
    createRouter,
    RouterProvider,
} from "@tanstack/react-router"
import { render, screen, within } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { afterEach, describe, expect, it, vi } from "vitest"
import { wikiApi } from "../../../../shared/api/hooks/wiki"
import { Wiki } from "."

const pages = [
    { id: "a", title: "Handbook", parentId: null, private: false, canHide: true },
    { id: "b", title: "Holidays", parentId: "a", private: false, canHide: true },
    { id: "c", title: "Onboarding", parentId: null, private: false, canHide: true },
]

function show(canEdit: boolean, deleted: object[] = []) {
    vi.spyOn(wikiApi, "wikiIndex").mockResolvedValue({
        pages,
        deleted,
        canEdit,
        filesEnabled: false,
    } as never)
    vi.spyOn(wikiApi, "wikiPage").mockResolvedValue({
        id: "a",
        title: "Handbook",
        body: "",
        private: false,
        draft: false,
        writers: [],
        editor: "Ada",
        updatedAt: "2026-01-02T10:00:00Z",
        revision: 1,
    } as never)
    vi.spyOn(wikiApi, "listWikiFiles").mockResolvedValue({ items: [] } as never)
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
    const router = createRouter({
        routeTree: createRootRoute({ component: () => <Wiki workspace="acme" /> }),
        history: createMemoryHistory(),
    })
    render(
        <QueryClientProvider client={client}>
            <RouterProvider router={router} />
        </QueryClientProvider>,
    )
}

afterEach(() => vi.restoreAllMocks())

describe("The wiki", () => {
    it("opens the first shared page and folds the pages under it", async () => {
        show(true)
        expect(await screen.findByRole("heading", { name: "Handbook" })).toBeTruthy()
        expect(screen.getByRole("link", { name: "Holidays" })).toBeTruthy()
        await userEvent.click(screen.getByRole("button", { name: "Collapse Handbook" }))
        expect(screen.queryByRole("link", { name: "Holidays" })).toBeNull()
    })

    it("filters the pages by title, opening the pages above a match", async () => {
        show(true)
        await userEvent.click(await screen.findByRole("button", { name: "Collapse Handbook" }))
        const filter = screen.getByRole("searchbox", { name: "Filter pages by title" })
        await userEvent.type(filter, "holi")
        const shared = within(screen.getByRole("region", { name: "Workspace pages" }))
        expect(shared.getByRole("link", { name: "Holidays" })).toBeTruthy()
        expect(shared.getByRole("link", { name: "Handbook" })).toBeTruthy()
        expect(shared.queryByRole("link", { name: "Onboarding" })).toBeNull()
        await userEvent.type(filter, "x")
        expect(screen.getByText("No page title matches “holix”.")).toBeTruthy()
        await userEvent.clear(filter)
        expect(screen.getByRole("link", { name: "Onboarding" })).toBeTruthy()
        expect(screen.getByRole("link", { name: "Holidays" })).toBeTruthy()
    })

    it("offers no writing to someone who only reads", async () => {
        show(false)
        await screen.findByRole("heading", { name: "Handbook" })
        expect(screen.queryByRole("button", { name: "Edit page" })).toBeNull()
        expect(screen.queryByRole("button", { name: "New page" })).toBeNull()
        expect(screen.queryByRole("region", { name: "Private" })).toBeNull()
    })

    it("restores a deleted page", async () => {
        const restore = vi.spyOn(wikiApi, "restoreWikiPage").mockResolvedValue(undefined as never)
        show(true, [
            {
                id: "c",
                title: "Old notes",
                private: false,
                deletedBy: "Bo",
                deletedAt: "2026-01-01T00:00:00Z",
            },
        ])
        await userEvent.click(await screen.findByText("Deleted pages (1)"))
        await userEvent.click(screen.getByRole("button", { name: "Restore Old notes" }))
        expect(restore.mock.calls[0][0]).toEqual({ page: "c" })
    })
})
