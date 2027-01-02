import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import {
    createMemoryHistory,
    createRootRoute,
    createRouter,
    RouterProvider,
} from "@tanstack/react-router"
import { render, screen } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { afterEach, describe, expect, it, vi } from "vitest"
import { inboxApi } from "../../shared/api/hooks/inbox"
import { MyWork } from "./MyWork"

const row = (number: number, stateGroup: string) => ({
    projectKey: "ATL",
    projectName: "Atlas",
    id: "i" + number,
    number,
    title: "Item " + number,
    state: stateGroup,
    stateGroup,
    priority: "none",
    dueDate: "",
})

afterEach(() => vi.restoreAllMocks())

describe("My work", () => {
    it("folds finished work, then shows the latest ten and offers the rest", async () => {
        const done = Array.from({ length: 12 }, (_, i) => row(i + 2, "completed"))
        vi.spyOn(inboxApi, "myWork").mockResolvedValue({
            items: [row(1, "started"), ...done],
        } as never)
        const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
        const router = createRouter({
            routeTree: createRootRoute({ component: () => <MyWork workspace="acme" /> }),
            history: createMemoryHistory(),
        })
        render(
            <QueryClientProvider client={client}>
                <RouterProvider router={router} />
            </QueryClientProvider>,
        )
        const toggle = await screen.findByRole("button", { name: /^Done\s*12$/ })
        expect(screen.getByText("Item 1")).toBeTruthy()
        expect(screen.queryByText("Item 2")).toBeNull()
        await userEvent.click(toggle)
        expect(screen.getByText("Item 11")).toBeTruthy()
        expect(screen.queryByText("Item 12")).toBeNull()
        await userEvent.click(screen.getByRole("button", { name: "Show all (12)" }))
        expect(screen.getByText("Item 13")).toBeTruthy()
    })
})
