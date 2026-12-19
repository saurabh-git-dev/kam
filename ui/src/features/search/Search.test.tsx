import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import {
    createMemoryHistory,
    createRootRoute,
    createRouter,
    RouterProvider,
} from "@tanstack/react-router"
import { render, screen } from "@testing-library/react"
import { afterEach, describe, expect, it, vi } from "vitest"
import { itemsApi } from "../../shared/api/hooks/items"
import { Search } from "./Search"

function show() {
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
    const router = createRouter({
        routeTree: createRootRoute({ component: () => <Search workspace="acme" /> }),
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
    history.replaceState(null, "", "/")
})

describe("Search", () => {
    it("searches for the words in the address and shows pages and items", async () => {
        history.replaceState(null, "", "/search?q=plan")
        const search = vi.spyOn(itemsApi, "searchItems").mockResolvedValue({
            pages: [{ id: "p", title: "Plans", private: false, excerpt: "", total: 1 }],
            items: [
                {
                    id: "i",
                    projectKey: "ATL",
                    number: 4,
                    title: "Plan the week",
                    projectName: "kam",
                    state: "Todo",
                    priority: "none",
                    assignees: "",
                    archived: false,
                    excerpt: "",
                },
            ],
            more: false,
        } as never)
        show()
        expect(await screen.findByRole("link", { name: "Plans" })).toBeTruthy()
        expect(screen.getByRole("link", { name: "ATL-4 · Plan the week" })).toBeTruthy()
        expect(search.mock.calls[0][0]).toEqual({ q: "plan" })
        expect(
            (screen.getByLabelText("Search projects and the wiki") as HTMLInputElement).value,
        ).toBe("plan")
    })

    it("says when nothing matches", async () => {
        history.replaceState(null, "", "/search?q=zzz")
        vi.spyOn(itemsApi, "searchItems").mockResolvedValue({
            pages: [],
            items: [],
            more: false,
        } as never)
        show()
        expect(await screen.findByText(/Nothing matches “zzz”/)).toBeTruthy()
    })
})
