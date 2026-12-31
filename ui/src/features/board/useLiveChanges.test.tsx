import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { act, renderHook, waitFor } from "@testing-library/react"
import type { ReactNode } from "react"
import { afterEach, expect, it, vi } from "vitest"
import { inboxApi } from "../../shared/api/hooks/inbox"
import { projectsApi } from "../../shared/api/hooks/projects"
import type { LiveChange } from "./liveChanges"
import { useLiveChanges } from "./useLiveChanges"

const change = (id: number, itemId: string, field = "state"): LiveChange => ({
    id,
    itemId,
    number: 1,
    field,
    at: "2026-12-20T09:00:00Z",
    actorName: "Kai",
    mentionsMe: false,
    newValue: "",
    commentId: null,
    reaction: "",
})

afterEach(() => vi.restoreAllMocks())

async function board(showOnBoard = true) {
    const server = { unread: [] as LiveChange[], recent: [] as LiveChange[] }
    vi.spyOn(inboxApi, "liveChanges").mockResolvedValue({
        showOnBoard,
        sound: false,
        soundMinutes: 5,
    })
    vi.spyOn(projectsApi, "projectChanges").mockImplementation(async () => ({
        changes: server.unread as never,
    }))
    vi.spyOn(projectsApi, "recentChanges").mockImplementation(async ({ after }) => ({
        newest: Math.max(1, ...server.recent.map((one) => one.id)),
        changes: (after ? server.recent.filter((one) => one.id > Number(after)) : []) as never,
    }))
    const seen = vi.spyOn(projectsApi, "seeChanges").mockImplementation(async ({ body }) => {
        server.unread = server.unread.filter((one) => !body.ids.includes(one.id))
    })
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
    const hook = renderHook(
        ({ selected }: { selected?: string }) =>
            useLiveChanges({ workspace: "main", projectKey: "ATL", connected: true, selected }),
        {
            initialProps: {} as { selected?: string },
            wrapper: ({ children }: { children: ReactNode }) => (
                <QueryClientProvider client={client}>{children}</QueryClientProvider>
            ),
        },
    )
    await waitFor(() => expect(projectsApi.recentChanges).toHaveBeenCalled())
    await act(async () => {})
    return {
        hook,
        seen,
        async hears(next: Partial<typeof server>) {
            Object.assign(server, next)
            await act(async () => hook.result.current.changed())
            await act(async () => {})
        },
    }
}

it("highlights a notification and puts a dot on any other change, never both", async () => {
    const { hook, hears } = await board()
    await hears({ unread: [change(3, "b")], recent: [change(2, "a"), change(3, "b")] })
    await waitFor(() => expect([...hook.result.current.dots.keys()]).toEqual(["a"]))
    expect([...hook.result.current.highlights.keys()]).toEqual(["b"])
    await hears({ unread: [] })
    await waitFor(() => expect(hook.result.current.highlights.size).toBe(0))
    expect([...hook.result.current.dots.keys()]).toEqual(["a"])
})

it("takes the dot off when the item is opened, and hands the item what comes after", async () => {
    const { hook, hears } = await board()
    await hears({ recent: [change(2, "a")] })
    await waitFor(() => expect(hook.result.current.dots.size).toBe(1))
    hook.rerender({ selected: "a" })
    expect(hook.result.current.dots.size).toBe(0)
    expect(hook.result.current.open).toEqual([])
    await hears({ recent: [change(2, "a"), change(4, "a")] })
    await waitFor(() => expect(hook.result.current.open.map((one) => one.id)).toEqual([4]))
    hook.rerender({})
    expect(hook.result.current.dots.size).toBe(0)
})

it("stops showing what is read at once", async () => {
    const { hook, seen, hears } = await board()
    await hears({ unread: [change(3, "b")] })
    await waitFor(() => expect(hook.result.current.highlights.size).toBe(1))
    await act(async () => hook.result.current.markRead([change(3, "b")]))
    expect(seen).toHaveBeenCalledWith({ key: "ATL", body: { ids: [3] } })
    expect(hook.result.current.highlights.size).toBe(0)
})

it("shows nothing on the board when the person turned it off, but still tells the open item", async () => {
    const { hook, hears } = await board(false)
    await waitFor(() => expect(hook.result.current.shown).toBe(false))
    hook.rerender({ selected: "b" })
    await hears({ unread: [change(3, "b")], recent: [change(2, "a")] })
    await waitFor(() => expect(hook.result.current.open).toHaveLength(1))
    expect(hook.result.current.highlights.size + hook.result.current.dots.size).toBe(0)
})

it("leaves a reaction to the person's comment off the card, but tells the open item", async () => {
    const { hook, hears } = await board()
    const reaction = { ...change(5, "b"), field: "reaction", commentId: 4, reaction: "👍" }
    await hears({ unread: [reaction] })
    await waitFor(() => expect(hook.result.current.unread).toHaveLength(1))
    expect(hook.result.current.highlights.size).toBe(0)
    hook.rerender({ selected: "b" })
    expect(hook.result.current.open).toEqual([reaction])
})
