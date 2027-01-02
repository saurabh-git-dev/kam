import { screen, waitFor, within } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { afterEach, describe, expect, it, vi } from "vitest"
import {
    backgroundWorkOptions,
    integrationErrorsOptions,
    pausedSignInOptions,
    settingsApi,
} from "../../shared/api/hooks/settings"
import { BackgroundWork } from "./BackgroundWork"
import { LastError } from "./LastError"
import { PausedSignIn } from "./PausedSignIn"
import { renderSettings } from "./testing"

const workOf = (name: string, failures = 0) => ({
    name,
    ranAt: "2026-12-01T10:00:00Z",
    okAt: failures ? null : "2026-12-01T10:00:00Z",
    failures,
    error: failures ? "Refused" : "",
    errorAt: failures ? "2026-12-01T10:00:00Z" : null,
    doing: "Sending",
})

afterEach(() => vi.restoreAllMocks())

describe("Background work", () => {
    it("opens with how many kinds work and fail, and clears an error from its icon", async () => {
        const clear = vi.spyOn(settingsApi, "clearWorkError").mockResolvedValue(undefined as never)
        renderSettings(<BackgroundWork />, {
            known: [[backgroundWorkOptions().queryKey, [workOf("inbox"), workOf("email", 3)]]],
        })
        const now = within(screen.getByLabelText("Now"))
        expect(now.getByText("Failing").nextSibling?.textContent).toBe("1")
        expect(screen.getByText("Failing, 3 in a row")).toBeTruthy()
        expect(screen.getByText("Inbox: turns changes into notifications")).toBeTruthy()
        expect(screen.getAllByRole("button", { name: "Details" })).toHaveLength(1)
        await userEvent.click(screen.getByRole("button", { name: "Clear error" }))
        await waitFor(() => expect(clear).toHaveBeenCalledWith({ body: { name: "email" } }))
    })
})

describe("Last error and paused sign-in", () => {
    it("clears the last error of an integration", async () => {
        const clear = vi
            .spyOn(settingsApi, "clearIntegrationError")
            .mockResolvedValue(undefined as never)
        renderSettings(<LastError of="email" />, {
            known: [
                [
                    integrationErrorsOptions().queryKey,
                    [
                        {
                            integration: "email",
                            at: "2026-12-01T10:00:00Z",
                            doing: "Sending",
                            message: "No route",
                        },
                    ],
                ],
            ],
        })
        expect(screen.getByText("Failed while sending", { exact: false })).toBeTruthy()
        await userEvent.click(screen.getByRole("button", { name: "Details" }))
        expect(screen.getByText("No route")).toBeTruthy()
        await userEvent.click(screen.getByRole("button", { name: "Clear" }))
        await waitFor(() => expect(clear).toHaveBeenCalledWith({ body: { integration: "email" } }))
    })

    it("turns a provider on again after a restore", async () => {
        const resume = vi.spyOn(settingsApi, "resumeSignIn").mockResolvedValue(undefined as never)
        renderSettings(<PausedSignIn />, {
            known: [
                [
                    pausedSignInOptions().queryKey,
                    [{ id: 4, kind: "provider", provider: "Google", person: "", pausedAt: "" }],
                ],
            ],
        })
        const list = within(screen.getByRole("list", { name: "Turned off" }))
        await userEvent.click(list.getByRole("button", { name: "Turn on again" }))
        await waitFor(() =>
            expect(resume).toHaveBeenCalledWith({ body: { kind: "provider", id: 4 } }),
        )
    })
})
