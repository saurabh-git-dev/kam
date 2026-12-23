import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { renderHook, waitFor } from "@testing-library/react"
import type { ReactNode } from "react"
import { afterEach, expect, it, vi } from "vitest"
import { projectsApi } from "../../../shared/api/hooks/projects"
import { fakeData, fakeItem } from "../components/ProjectBoard/boardFake"
import { unreadByItem, type LiveChange } from "../liveChanges"
import { useUnloadedUpdates } from "./useUnloadedUpdates"

afterEach(() => vi.restoreAllMocks())

const items = [fakeItem(1), fakeItem(2)]
function run(unread: string[], loaded: typeof items | undefined = items) {
    const ask = vi
        .spyOn(projectsApi, "board")
        .mockResolvedValue(fakeData({ items: [fakeItem(1), fakeItem(9)] }))
    const highlights = unreadByItem(unread.map((itemId, id) => ({ id, itemId }) as LiveChange))
    const client = new QueryClient()
    const wrapper = ({ children }: { children: ReactNode }) => (
        <QueryClientProvider client={client}>{children}</QueryClientProvider>
    )
    const { result } = renderHook(
        () =>
            useUnloadedUpdates({ workspace: "main", projectKey: "ATL", items: loaded, highlights }),
        { wrapper },
    )
    return { ask, result }
}

it("asks for the unread items only, and gives those that are not loaded", async () => {
    const { ask, result } = run(["i1", "i9"])
    await waitFor(() => expect(result.current?.items.map((item) => item.id)).toEqual(["i9"]))
    expect(ask.mock.calls.map(([query]) => query)).toEqual([
        { key: "ATL", state: "none", unread: "1" },
    ])
})

it("asks for nothing when every one is loaded, or none is needed", () => {
    expect(run(["i1", "i2"]).ask).not.toHaveBeenCalled()
    expect(run([]).ask).not.toHaveBeenCalled()
})
