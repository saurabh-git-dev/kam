import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { render, screen, waitFor, within } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import type { ReactNode } from "react"
import { afterEach, describe, expect, it, vi } from "vitest"
import { authApi } from "../../shared/api/hooks/auth"
import { Calendar } from "./Calendar"
import { MyProviders } from "./MyProviders"

afterEach(() => vi.restoreAllMocks())

function show(page: ReactNode) {
    render(
        <QueryClientProvider
            client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
        >
            {page}
        </QueryClientProvider>,
    )
}

describe("The ways to sign in", () => {
    it("list the linked ones, say why the only one can't be unlinked, and offer the others", async () => {
        vi.spyOn(authApi, "myProviders").mockResolvedValue({
            available: [
                { id: "g", kind: "google", name: "Google", required: false },
                { id: "h", kind: "github", name: "GitHub", required: false },
            ],
            providers: [
                {
                    id: "g",
                    kind: "google",
                    name: "Google",
                    account: "ada@example.com",
                    enabled: true,
                    required: false,
                },
            ],
            password: false,
            passwordAllowed: true,
            passwordLogin: true,
        })
        const link = vi.spyOn(authApi, "linkMyProvider").mockReturnValue(new Promise(() => {}))
        show(<MyProviders />)
        await userEvent.click(await screen.findByRole("button", { name: /^Ways to sign in/ }))
        const list = await screen.findByRole("list", { name: "Ways to sign in" })
        const rows = within(list).getAllByRole("listitem")
        expect(rows[0].textContent).toContain("Your only way to sign in. Set a password first.")
        expect(
            (within(rows[0]).getByRole("button", { name: "Unlink" }) as HTMLButtonElement).disabled,
        ).toBe(true)
        await userEvent.click(within(rows[1]).getByRole("button", { name: "Link" }))
        await waitFor(() => expect(link).toHaveBeenCalledWith({ provider: "h" }))
        expect(within(rows[2]).getByRole("button", { name: "Set a password" })).toBeTruthy()
    })
})

describe("The calendar link", () => {
    it("shows the link first, and folds making a new one away", async () => {
        vi.spyOn(authApi, "calendarLink").mockResolvedValue({
            on: true,
            link: { createdAt: "2026-01-02T10:00:00Z", usedAt: null },
        })
        show(<Calendar />)
        expect(await screen.findByText(/not read yet/)).toBeTruthy()
        expect(screen.getByRole("button", { name: "Remove" })).toBeTruthy()
        const advanced = screen.getByRole("button", { name: "A new link" })
        expect(advanced.getAttribute("aria-expanded")).toBe("false")
        expect(screen.queryByRole("button", { name: "New link" })).toBeNull()
    })
})
