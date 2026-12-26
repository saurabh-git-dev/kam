import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { render, screen } from "@testing-library/react"
import { afterEach, describe, expect, it, vi } from "vitest"
import { authApi } from "../../shared/api/hooks/auth"
import { Authorize } from "./Authorize"

afterEach(() => {
    vi.restoreAllMocks()
    vi.unstubAllGlobals()
    history.replaceState(null, "", "/")
})

describe("Connecting an app", () => {
    it("asks kam about the app with the app's own query and shows what it asks for", async () => {
        history.replaceState(null, "", "/oauth/authorize?client_id=abc&state=x")
        vi.spyOn(authApi, "showMe").mockResolvedValue({ email: "pat@example.com" } as never)
        const fetch = vi.fn(async () =>
            Response.json({
                redirect: "",
                agent: false,
                can: ["items.read"],
                from: "",
                local: false,
                name: "Notes app",
                own: true,
                to: "notes.example.com",
            }),
        )
        vi.stubGlobal("fetch", fetch)
        render(
            <QueryClientProvider
                client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
            >
                <Authorize signIn={null} />
            </QueryClientProvider>,
        )
        expect(await screen.findByText("Connect Notes app?")).toBeTruthy()
        const urls = fetch.mock.calls.map((call: unknown[]) => String(call[0]))
        expect(urls.some((url) => url.endsWith("/api/oauth/request?client_id=abc&state=x"))).toBe(
            true,
        )
    })
})
