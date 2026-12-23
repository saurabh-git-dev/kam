import type { AIChatsRow } from "@kam/api"
import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { act, render, renderHook, screen, waitFor, within } from "@testing-library/react"
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"
import { pilotApi, pilotKeys } from "../../../../shared/api/hooks/pilot"
import { placeOf, usePilotChat } from "../../hooks/usePilotChat"
import { ask, reloadChat, useAnswer } from "../../pilotAnswer"
import { ChatList } from "./ChatList"

vi.mock("@tanstack/react-router", async (original) => ({
    ...(await original<typeof import("@tanstack/react-router")>()),
    useRouter: () => ({ history: { push: vi.fn() } }),
}))

const row = (id: string, more: Partial<AIChatsRow> = {}): AIChatsRow => ({
    id,
    title: "Chat " + id,
    usedAt: "2026-12-23T10:00:00Z",
    category: "",
    archived: false,
    working: false,
    unread: false,
    ...more,
})

const list = (client: QueryClient, id?: string) => (
    <QueryClientProvider client={client}>
        <ChatList workspace="w" id={id} open close={vi.fn()} />
    </QueryClientProvider>
)
function Open() {
    usePilotChat("w", placeOf("?chat=a"), vi.fn())
    return <ChatList workspace="w" id="a" open close={vi.fn()} />
}
const link = (id: string) => screen.findByTitle("Chat " + id)
const dot = async (id: string) => within(await link(id)).queryByRole("img")

describe("the list of chats", () => {
    let client: QueryClient
    let rows: AIChatsRow[]
    beforeEach(() => {
        client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
        vi.spyOn(pilotApi, "listChats").mockImplementation(async () => ({ items: rows, next: "" }))
        vi.spyOn(pilotApi, "chatFilters").mockResolvedValue({ categories: [], archived: false })
    })
    afterEach(() => vi.restoreAllMocks())

    it("pulses for a chat at work and marks an unseen answer, and work wins", async () => {
        rows = [
            row("a", { working: true }),
            row("b", { unread: true }),
            row("c", { working: true, unread: true }),
            row("d"),
        ]
        render(list(client))
        for (const id of ["a", "c"]) {
            expect((await dot(id))?.getAttribute("aria-label")).toBe("Working")
            expect((await dot(id))?.className).toContain("animate-pulse")
        }
        expect((await dot("b"))?.getAttribute("aria-label")).toBe("New answer")
        expect((await dot("b"))?.className).not.toContain("animate-pulse")
        expect(await dot("d")).toBeNull()
    })

    it("asks for the list again only while a chat is at work", async () => {
        vi.useFakeTimers({ shouldAdvanceTime: true })
        try {
            rows = [row("a", { working: true })]
            render(list(client))
            await link("a")
            rows = [row("a", { unread: true })]
            await act(() => vi.advanceTimersByTimeAsync(3100))
            expect((await dot("a"))?.getAttribute("aria-label")).toBe("New answer")
            const calls = vi.mocked(pilotApi.listChats).mock.calls.length
            await act(() => vi.advanceTimersByTimeAsync(10_000))
            expect(pilotApi.listChats).toHaveBeenCalledTimes(calls)
        } finally {
            vi.useRealTimers()
        }
    })

    it("pulses while an answer is written in this tab", async () => {
        let send!: ReadableStreamDefaultController<Uint8Array>
        const body = new ReadableStream<Uint8Array>({ start: (control) => void (send = control) })
        vi.stubGlobal(
            "fetch",
            vi.fn(async () => new Response(body)),
        )
        try {
            rows = [row("live")]
            render(list(client))
            expect(await dot("live")).toBeNull()
            const { result } = renderHook(() => useAnswer("live"))
            await act(() => ask("/x", "live", { text: "Why?" }, 0, async () => {}))
            expect((await dot("live"))?.getAttribute("aria-label")).toBe("Working")
            send.enqueue(new TextEncoder().encode('{"end":true}\n'))
            await waitFor(() => expect(result.current).toBeUndefined())
            expect(await dot("live")).toBeNull()
        } finally {
            vi.unstubAllGlobals()
        }
    })

    it("clears the dot of a chat that is opened, also after it is left", async () => {
        rows = [row("a", { unread: true })]
        vi.spyOn(pilotApi, "showChat").mockImplementation(async () => {
            rows = [row("a")]
            return { messages: [], projects: [], working: false } as never
        })
        vi.spyOn(pilotApi, "aIStatus").mockResolvedValue({ enabled: true, projects: [] } as never)
        const view = render(list(client))
        expect(await dot("a")).toBeTruthy()
        view.rerender(
            <QueryClientProvider client={client}>
                <Open />
            </QueryClientProvider>,
        )
        expect(await dot("a")).toBeNull()
        await waitFor(() =>
            expect(
                client.getQueryData<AIChatsRow[]>([...pilotKeys.chats("w"), false, null])?.[0]
                    .unread,
            ).toBe(false),
        )
        view.rerender(list(client))
        expect(await dot("a")).toBeNull()
    })

    it("does not load, and so mark as seen, a chat that is no longer on screen", async () => {
        const show = vi.spyOn(pilotApi, "showChat")
        const key = pilotKeys.chat("w", "a")
        client.setQueryData(key, { messages: [] })
        await reloadChat(client, key, false)
        expect(show).not.toHaveBeenCalled()
        expect(client.getQueryData(key)).toBeUndefined()
    })
})
