import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { render, screen, within } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { afterEach, describe, expect, it, vi } from "vitest"
import { authApi } from "../../shared/api/hooks/auth"
import { setShow } from "../../shared/lib/confirm"
import { Sessions } from "./Sessions"

afterEach(() => {
    vi.restoreAllMocks()
    setShow(undefined)
})

const at = "2026-12-01T10:00:00Z"

describe("The sessions", () => {
    it("count in the header, mark this device, and revoke only the others", async () => {
        setShow((_question, go) => go())
        vi.spyOn(authApi, "mySessions").mockResolvedValue({
            items: [
                {
                    id: "a",
                    current: true,
                    device: "Chrome on Windows",
                    provider: "",
                    createdAt: at,
                    usedAt: at,
                },
                {
                    id: "b",
                    current: false,
                    device: "",
                    provider: "Google",
                    createdAt: at,
                    usedAt: at,
                },
            ],
            next: "",
        })
        const end = vi.spyOn(authApi, "endMySession").mockResolvedValue()
        render(
            <QueryClientProvider
                client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
            >
                <Sessions />
            </QueryClientProvider>,
        )
        expect((await screen.findByLabelText("Sessions now")).textContent).toBe("2 active")
        await userEvent.click(screen.getByRole("button", { name: /^Sessions/ }))
        const rows = within(await screen.findByRole("list", { name: "Sessions" })).getAllByRole(
            "listitem",
        )
        expect(rows[0].textContent).toContain("This device")
        expect(rows[0].textContent).toContain("Password")
        expect(within(rows[0]).queryByRole("button", { name: "Revoke" })).toBeNull()
        expect(rows[1].textContent).toContain("Unknown device")
        expect(rows[1].textContent).toContain("Google")
        await userEvent.click(within(rows[1]).getByRole("button", { name: "Revoke" }))
        expect(end).toHaveBeenCalledWith({ session: "b" })
        expect(screen.getByRole("button", { name: "Sign out everywhere else" })).toBeTruthy()
    })
})
