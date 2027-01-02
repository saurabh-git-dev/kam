import type { SessionRow } from "@kam/api"
import userEvent from "@testing-library/user-event"
import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { act, fireEvent, render, renderHook, screen, waitFor, within } from "@testing-library/react"
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"
import { pilotApi, pilotKeys } from "../../../../shared/api/hooks/pilot"
import { placeOf, usePilotChat } from "../../hooks/usePilotChat"
import { ask, reloadChat, useAnswer } from "../../pilotAnswer"
import { ChatList } from "./ChatList"

vi.mock("@tanstack/react-router", async (original) => ({
    ...(await original<typeof import("@tanstack/react-router")>()),
    useRouter: () => ({ history: { push: vi.fn() } }),
}))

const row = (id: string, more: Partial<SessionRow> = {}): SessionRow => ({
    id,
    title: "Chat " + id,
    usedAt: "2026-12-23T10:00:00Z",
    archived: false,
    working: false,
    unread: false,
    surface: "chat",
    parentId: null,
    place: "Pilot chat",
    placeName: "",
    state: "done",
    kind: "session",
    ...more,
})

const list = (client: QueryClient, id?: string) => (
    <QueryClientProvider client={client}>
        <ChatList workspace="w" id={id} open close={vi.fn()} />
    </QueryClientProvider>
)
function Open() {
    usePilotChat("w", placeOf("/pilot/chats/a", ""), vi.fn())
    return <ChatList workspace="w" id="a" open close={vi.fn()} />
}
const link = (id: string) => screen.findByTitle("Chat " + id)
const titles = async () => (await screen.findAllByTitle(/^Chat /)).map((one) => one.title)
const dot = async (id: string) => within(await link(id)).queryByRole("img")

describe("the list of chats", () => {
    let client: QueryClient
    let rows: SessionRow[]
    beforeEach(() => {
        client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
        vi.spyOn(pilotApi, "listSessions").mockImplementation(async () => ({
            items: rows,
            next: "",
        }))
        vi.spyOn(pilotApi, "sessionFilters").mockResolvedValue({
            archived: false,
            sessions: false,
            places: [],
        })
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

    it("lists the sessions of other places with their place, sub sessions folded under their parent", async () => {
        vi.spyOn(pilotApi, "sessionFilters").mockResolvedValue({
            archived: false,
            sessions: true,
            places: [],
        })
        rows = [
            row("s", { surface: "sub", place: "Sub sessions", parentId: "p" }),
            row("x", { surface: "comment", place: "Comments" }),
            row("p", { surface: "slack", place: "Slack" }),
        ]
        render(list(client))
        await userEvent.click(await screen.findByRole("button", { name: "Show chats" }))
        await userEvent.click(
            await screen.findByRole("menuitemradio", { name: /Other sessions/, hidden: true }),
        )
        await waitFor(() =>
            expect(pilotApi.listSessions).toHaveBeenLastCalledWith(
                { sessions: true },
                expect.anything(),
            ),
        )
        expect(await titles()).toEqual(["Chat x", "Chat p"])
        expect(within(await link("p")).getByText(/^Slack/)).toBeTruthy()
        const fold = screen.getByRole("button", { name: "Sub sessions of Chat p" })
        expect(fold.getAttribute("aria-expanded")).toBe("false")
        fireEvent.click(fold) // The filter menu is still open over the list.
        expect(await titles()).toEqual(["Chat x", "Chat p", "Chat s"])
        expect(within(await link("s")).getByRole("img", { name: "Done" })).toBeTruthy()
        expect(screen.getByText("Other sessions", { selector: "p" })).toBeTruthy()
        expect(screen.queryByRole("menuitemradio", { name: /Archived/, hidden: true })).toBeNull()
        fireEvent.click(fold)
        expect(await titles()).toEqual(["Chat x", "Chat p"])
    })

    it("keeps a group open while one of its sub sessions is shown", async () => {
        rows = [row("s", { surface: "sub", parentId: "p" }), row("p")]
        render(list(client, "s"))
        expect((await link("s")).getAttribute("aria-current")).toBe("page")
        expect(
            screen
                .getByRole("button", { name: "Sub sessions of Chat p" })
                .getAttribute("aria-expanded"),
        ).toBe("true")
    })

    it("opens a group by itself while a sub session works or needs a look, and counts them", async () => {
        rows = [
            row("s", { surface: "sub", parentId: "p", kind: "sub", state: "empty" }),
            row("c", { surface: "sub", parentId: "p", kind: "collector" }),
            row("p"),
            row("f", { state: "failed" }),
        ]
        render(list(client))
        const fold = await screen.findByRole("button", { name: "Sub sessions of Chat p" })
        expect(fold.getAttribute("aria-expanded")).toBe("true")
        expect(
            within(await link("p")).getByLabelText("2 sub sessions, ended without an answer"),
        ).toBeTruthy()
        expect(within(await link("c")).getByText(/^Collector/)).toBeTruthy()
        expect(within(await link("f")).getByRole("img", { name: "Failed" })).toBeTruthy()
        fireEvent.click(fold)
        expect(fold.getAttribute("aria-expanded")).toBe("false")
        // Something ended badly, so the list offers to show only that.
        await userEvent.click(screen.getByRole("button", { name: "Needs attention" }))
        await waitFor(() =>
            expect(pilotApi.listSessions).toHaveBeenLastCalledWith(
                { attention: true },
                expect.anything(),
            ),
        )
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
            const calls = vi.mocked(pilotApi.listSessions).mock.calls.length
            await act(() => vi.advanceTimersByTimeAsync(10_000))
            expect(pilotApi.listSessions).toHaveBeenCalledTimes(calls)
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
        vi.spyOn(pilotApi, "showSession").mockImplementation(async () => {
            rows = [row("a")]
            return {
                messages: [],
                projects: [],
                working: false,
                about: { state: "done" },
            } as never
        })
        vi.spyOn(pilotApi, "listSubSessions").mockResolvedValue({ items: [], next: "" })
        vi.spyOn(pilotApi, "status").mockResolvedValue({ enabled: true, projects: [] } as never)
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
                client.getQueryData<SessionRow[]>(pilotKeys.sessionList("w", {}))?.[0].unread,
            ).toBe(false),
        )
        view.rerender(list(client))
        expect(await dot("a")).toBeNull()
    })

    it("does not load, and so mark as seen, a chat that is no longer on screen", async () => {
        const show = vi.spyOn(pilotApi, "showSession")
        const key = pilotKeys.session("w", "a")
        client.setQueryData(key, { messages: [] })
        await reloadChat(client, key, false)
        expect(show).not.toHaveBeenCalled()
        expect(client.getQueryData(key)).toBeUndefined()
    })
})
