import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { act, render, screen, waitFor, within } from "@testing-library/react"
import { afterEach, describe, expect, it, vi } from "vitest"
import { WorkspaceShell } from "./WorkspaceShell"
import { pilotApi, pilotKeys } from "../shared/api/hooks/pilot"
import { ask } from "../features/pilot/pilotAnswer"

vi.mock("@tanstack/react-router", async (original) => ({
    ...(await original<typeof import("@tanstack/react-router")>()),
    useRouter: () => ({ subscribe: () => () => {}, history: { push: vi.fn() } }),
}))
vi.mock("../shared/lib/readSync", () => ({ useReadSync: () => {} }))

/** The app's frame with its side bar open, or closed as on a phone. */
async function frame(status: { working: boolean; unread: boolean }, open = true) {
    vi.stubGlobal("innerWidth", open ? 1280 : 400)
    vi.stubGlobal("matchMedia", () => ({
        matches: open,
        addEventListener: vi.fn(),
        removeEventListener: vi.fn(),
    }))
    const asked = vi.spyOn(pilotApi, "sessionStatus").mockImplementation(async () => status)
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
    render(
        <QueryClientProvider client={client}>
            <WorkspaceShell
                name="kam"
                projects={[]}
                person="Jordan"
                logout={vi.fn()}
                heading="Wiki"
                commands={null}
                workspace="w"
            >
                <p>Page</p>
            </WorkspaceShell>
        </QueryClientProvider>,
    )
    await waitFor(() =>
        expect(client.getQueryData([...pilotKeys.sessions("w"), "status"])).toEqual(status),
    )
    return { client, asked }
}
const label = () => screen.queryByRole("img", { name: /Working|New answer/ })

describe("the dot after Pilot in the side bar", () => {
    afterEach(() => {
        vi.restoreAllMocks()
        vi.unstubAllGlobals()
    })

    it.each([
        ["one or more chats at work", true, false, "Working"],
        ["one at work and another to be seen", true, true, "Working"],
        ["all finished, some to be seen", false, true, "New answer"],
        ["all seen", false, false, undefined],
    ])("%s", async (_, working, unread, wanted) => {
        await frame({ working, unread })
        await waitFor(() => expect(label()?.getAttribute("aria-label")).toBe(wanted))
        expect(!!label()?.className.includes("animate-pulse")).toBe(working)
        if (wanted)
            expect(
                within(screen.getByRole("complementary"))
                    .getByRole("link", { name: /Ask Pilot/ })
                    .contains(label()),
            ).toBe(true)
    })

    it("shows on the button that opens a closed side bar", async () => {
        await frame({ working: false, unread: true }, false)
        expect(screen.queryByRole("complementary")).toBeNull()
        await waitFor(() => expect(label()).toBeTruthy())
    })

    it("pulses for an answer written in this tab, and is read again when it ends", async () => {
        let send!: ReadableStreamDefaultController<Uint8Array>
        const body = new ReadableStream<Uint8Array>({ start: (control) => void (send = control) })
        const status = { working: false, unread: false }
        const { client, asked } = await frame(status)
        vi.stubGlobal(
            "fetch",
            vi.fn(async () => new Response(body)),
        )
        await act(() =>
            ask("/x", "c1", { text: "Why?" }, 0, () =>
                client.invalidateQueries({ queryKey: pilotKeys.sessions("w") }),
            ),
        )
        expect(label()?.getAttribute("aria-label")).toBe("Working")
        asked.mockResolvedValue({ working: false, unread: true })
        send.enqueue(new TextEncoder().encode('{"end":true}\n'))
        await waitFor(() => expect(label()?.getAttribute("aria-label")).toBe("New answer"))
    })
})
