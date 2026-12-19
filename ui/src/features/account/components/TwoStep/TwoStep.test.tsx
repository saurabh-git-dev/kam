import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { fireEvent, render, screen, waitFor, within } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { afterEach, describe, expect, it, vi } from "vitest"
import type { TwoStepAnswer } from "@kam/api"
import { authApi } from "../../../../shared/api/hooks/auth"
import { TwoStepSettings } from "."
import { CodeField } from "./CodeField"

afterEach(() => vi.restoreAllMocks())

const off: TwoStepAnswer = {
    address: "ada@example.com",
    allowed: ["app", "passkey", "email"],
    app: false,
    available: true,
    email: false,
    mailToConfirm: false,
    on: false,
    passkeys: [],
    proved: false,
    recoveryLeft: 0,
    required: false,
    signInAgain: [],
    usable: [],
}

function show(answer: TwoStepAnswer) {
    vi.spyOn(authApi, "twoStep").mockResolvedValue(answer)
    render(
        <QueryClientProvider
            client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
        >
            <TwoStepSettings />
        </QueryClientProvider>,
    )
}

describe("The two-step settings", () => {
    it("say in a folded block that it is off, and open to the steps one can add", async () => {
        show(off)
        const now = await screen.findByLabelText("Two-step sign-in now")
        expect(within(now).getByText("Off")).toBeTruthy()
        expect(within(now).queryByText("Required")).toBeNull()
        const block = screen.getByRole("button", { name: /Two-step sign-in/ })
        expect(block.getAttribute("aria-expanded")).toBe("false")
        await userEvent.click(block)
        expect(await screen.findByRole("list", { name: "Second steps" })).toBeTruthy()
        expect(screen.queryByText(/recovery codes left/)).toBeNull()
    })

    it("ask for the password before adding a step", async () => {
        show(off)
        await userEvent.click(await screen.findByRole("button", { name: /Two-step sign-in/ }))
        const list = await screen.findByRole("list", { name: "Second steps" })
        await userEvent.click(within(list).getAllByRole("button", { name: "Add" })[0])
        const dialog = await screen.findByRole("dialog", { hidden: true })
        expect(dialog.hasAttribute("data-open")).toBe(true)
        expect(within(dialog).getByText("Confirm that it is you")).toBeTruthy()
        expect(within(dialog).getByLabelText("Password")).toBeTruthy()
    })

    it("show what is on and whether it is required, with the steps' actions as icons inside", async () => {
        show({
            ...off,
            on: true,
            app: true,
            email: true,
            usable: ["app", "email"],
            recoveryLeft: 2,
            required: true,
        })
        const now = await screen.findByLabelText("Two-step sign-in now")
        expect(within(now).getByText("On")).toBeTruthy()
        expect(within(now).getByText("Required")).toBeTruthy()
        expect(within(now).getByText("Authenticator app")).toBeTruthy()
        expect(within(now).getByText("Email")).toBeTruthy()
        await userEvent.click(screen.getByRole("button", { name: /Two-step sign-in/ }))
        expect(await screen.findByRole("button", { name: "Ask for this first" })).toBeTruthy()
        expect(screen.getByRole("button", { name: "Remove Email" })).toBeTruthy()
        expect(screen.getByText("2 recovery codes left.")).toBeTruthy()
    })

    it("moves a step first", async () => {
        const prefer = vi.spyOn(authApi, "twoStepPrefer").mockResolvedValue(undefined as never)
        show({ ...off, on: true, app: true, email: true, usable: ["app", "email"] })
        await userEvent.click(await screen.findByRole("button", { name: /Two-step sign-in/ }))
        await userEvent.click(await screen.findByRole("button", { name: "Ask for this first" }))
        await waitFor(() => expect(prefer).toHaveBeenCalled())
        expect(prefer.mock.calls[0][0]).toMatchObject({ body: { kind: "email" } })
    })
})

describe("A code field", () => {
    it("keeps only six digits of what is pasted, and sends the form", () => {
        const submit = vi.fn((event: Event) => event.preventDefault())
        render(
            <form onSubmit={(event) => submit(event.nativeEvent)}>
                <CodeField way="app" />
            </form>,
        )
        const field = screen.getByLabelText<HTMLInputElement>("Code from your app")
        HTMLFormElement.prototype.requestSubmit ??= function () {
            this.dispatchEvent(new Event("submit", { bubbles: true, cancelable: true }))
        }
        fireEvent.paste(field, { clipboardData: { getData: () => "123 456" } })
        expect(field.value).toBe("123456")
        expect(submit).toHaveBeenCalled()
    })
})
