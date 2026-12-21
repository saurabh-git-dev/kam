import { screen, waitFor } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { afterEach, describe, expect, it, vi } from "vitest"
import { settingsApi, showOnboardingOptions } from "../../shared/api/hooks/settings"
import { meOf, renderSettings } from "../settings/testing"
import { FinishSetup } from "./FinishSetup"

vi.mock("@tanstack/react-router", async (original) => ({
    ...(await original<typeof import("@tanstack/react-router")>()),
    useRouter: () => ({ history: { push: vi.fn() } }),
}))

afterEach(() => vi.restoreAllMocks())

function show(onboarding: string | undefined, left: string[]) {
    const onNewProject = vi.fn()
    const me = meOf(["*"], { onboarding })
    renderSettings(<FinishSetup me={me} onNewProject={onNewProject} />, {
        me,
        known: [[showOnboardingOptions().queryKey, { step: onboarding, left }]],
    })
    return onNewProject
}

describe("Finish setting up", () => {
    it("lists only what is left, with links into the settings", async () => {
        const onNewProject = show("card", ["project", "chat", "pilot"])
        expect(screen.getAllByRole("listitem").map((one) => one.textContent)).toEqual([
            "Create a project",
            "Connect Slack",
            "Set up Pilot",
        ])
        expect(screen.getByRole("link", { name: "Set up Pilot" }).getAttribute("href")).toBe(
            "/settings/pilot",
        )
        await userEvent.click(screen.getByRole("button", { name: "Create a project" }))
        expect(onNewProject).toHaveBeenCalledOnce()
    })

    it("tells the server when it is dismissed", async () => {
        const set = vi.spyOn(settingsApi, "setOnboarding").mockResolvedValue(undefined)
        show("card", ["email"])
        await userEvent.click(screen.getByRole("button", { name: "Dismiss" }))
        await waitFor(() => expect(set).toHaveBeenCalledWith({ body: { step: "done" } }))
    })

    it.each([
        ["done", ["email"]],
        [undefined, ["email"]],
        ["card", []],
    ])("shows nothing at %s with %s left", (step, left) => {
        show(step, left)
        expect(screen.queryByText("Finish setting up")).toBeNull()
    })
})
