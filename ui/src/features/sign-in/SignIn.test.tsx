import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { render, screen, waitFor } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { afterEach, describe, expect, it, vi } from "vitest"
import { authApi } from "../../shared/api/hooks/auth"
import { Refused } from "../../shared/lib/request"
import { PasswordField } from "./AuthPage"
import { SignIn } from "./SignIn"

afterEach(() => vi.restoreAllMocks())

function show(onDone = vi.fn()) {
    render(
        <QueryClientProvider
            client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
        >
            <SignIn onDone={onDone} />
        </QueryClientProvider>,
    )
    return onDone
}

describe("Signing in", () => {
    it("offers the providers and the password, and signs in with the password", async () => {
        vi.spyOn(authApi, "pendingLink").mockResolvedValue(null as never)
        vi.spyOn(authApi, "signInOptions").mockResolvedValue({
            providers: [{ id: "g", kind: "google", name: "Google" }],
            password: true,
            reset: true,
            setup: false,
        } as never)
        const login = vi.spyOn(authApi, "login").mockResolvedValue(null as never)
        const onDone = show()
        const google = await screen.findByRole("link", { name: /Continue with Google/ })
        expect(google.getAttribute("href")).toBe("/api/auth/google/start/g")
        await userEvent.type(screen.getByLabelText("Username or email"), "ada")
        await userEvent.type(screen.getByLabelText("Password"), "a long password")
        await userEvent.click(screen.getByRole("button", { name: "Sign in" }))
        await waitFor(() => expect(onDone).toHaveBeenCalled())
        expect(login.mock.calls[0][0]).toMatchObject({
            body: { login: "ada", password: "a long password" },
        })
    })

    it("says so when the password is wrong", async () => {
        vi.spyOn(authApi, "pendingLink").mockResolvedValue(null as never)
        vi.spyOn(authApi, "signInOptions").mockResolvedValue({
            providers: [],
            password: true,
            reset: false,
            setup: false,
        } as never)
        vi.spyOn(authApi, "login").mockRejectedValue(new Refused(401, "no"))
        show()
        await userEvent.type(await screen.findByLabelText("Username or email"), "ada")
        await userEvent.type(screen.getByLabelText("Password"), "wrong")
        await userEvent.click(screen.getByRole("button", { name: "Sign in" }))
        expect((await screen.findByRole("alert")).textContent).toBe(
            "The username, email or password is not right.",
        )
    })
})

describe("A password field", () => {
    it("shows and hides what was typed", async () => {
        render(<PasswordField />)
        const field = screen.getByLabelText("Password")
        expect(field.getAttribute("type")).toBe("password")
        await userEvent.click(screen.getByRole("button", { name: "Show password" }))
        expect(field.getAttribute("type")).toBe("text")
    })
})
