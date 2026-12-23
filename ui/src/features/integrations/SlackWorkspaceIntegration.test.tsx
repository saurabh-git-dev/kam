import { fireEvent, screen, waitFor, within } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"
import type { WorkspaceStatusAnswer } from "@kam/api"
import { slackApi } from "../../shared/api/hooks/slack"
import { renderPage } from "./components/testing"
import { SlackWorkspaceIntegration } from "./SlackWorkspaceIntegration"

const slack = (change: Partial<WorkspaceStatusAnswer> = {}): WorkspaceStatusAnswer => ({
    appConnected: false,
    appCreated: false,
    appName: "kam",
    appCommand: "/kam",
    connected: false,
    createAppURL: "https://api.slack.com/apps?new_app=1",
    publicEndpoints: true,
    ...change,
})

beforeEach(() => {
    vi.spyOn(slackApi, "accountStatus").mockResolvedValue({ available: false })
})
afterEach(() => vi.restoreAllMocks())

describe("the Slack integration", () => {
    it("says first that Slack is not set up, and shows the three steps", async () => {
        vi.spyOn(slackApi, "workspaceStatus").mockResolvedValue(slack())
        renderPage(<SlackWorkspaceIntegration workspace="default" />)
        const status = await screen.findByRole("region", { name: "Status" })
        expect(status.textContent).toContain("Slack isn’t set up yet.")
        const steps = screen.getByRole("list", { name: "Set up Slack" })
        expect(within(steps).getAllByRole("listitem")).toHaveLength(3)
        expect(screen.getByRole("link", { name: "Create Slack app" })).toBeTruthy()
        expect(screen.queryByRole("button", { name: "Advanced" })).toBeNull()
    })

    it("saves the app's credentials and says what comes next", async () => {
        vi.spyOn(slackApi, "workspaceStatus").mockResolvedValue(slack())
        const save = vi.spyOn(slackApi, "saveAppCredentials").mockResolvedValue()
        renderPage(<SlackWorkspaceIntegration workspace="default" />)
        for (const [label, value] of [
            ["Client ID", "id"],
            ["Client Secret", "secret"],
            ["Signing Secret", "signing"],
        ])
            fireEvent.change(await screen.findByLabelText(label), { target: { value } })
        await userEvent.click(screen.getByRole("button", { name: "Save" }))
        await waitFor(() =>
            expect(save).toHaveBeenCalledWith({
                body: {
                    clientId: "id",
                    clientSecret: "secret",
                    signingSecret: "signing",
                    refreshToken: undefined,
                },
            }),
        )
        expect((await screen.findByRole("status")).textContent).toBe(
            "Saved. Install the app in step 2.",
        )
    })

    it("verifies an installed bot and folds the rest away", async () => {
        vi.spyOn(slackApi, "workspaceStatus").mockResolvedValue(
            slack({ appCreated: true, connected: true, teamName: "Team" }),
        )
        const verify = vi.spyOn(slackApi, "verifyWorkspace").mockResolvedValue()
        renderPage(<SlackWorkspaceIntegration workspace="default" />)
        const status = await screen.findByRole("region", { name: "Status" })
        expect(status.textContent).toContain("The Slack app is installed in Team.")
        expect(screen.getByRole("button", { name: "Advanced" })).toBeTruthy()
        await userEvent.click(screen.getByRole("button", { name: "Verify connection" }))
        await waitFor(() => expect(verify).toHaveBeenCalled())
        expect((await screen.findByRole("status")).textContent).toBe("The connection works.")
    })

    it("has no app icon to set before there is an app", async () => {
        vi.spyOn(slackApi, "workspaceStatus").mockResolvedValue(slack())
        renderPage(<SlackWorkspaceIntegration workspace="default" />)
        await screen.findByRole("region", { name: "Status" })
        expect(screen.queryByRole("button", { name: "App icon" })).toBeNull()
    })

    it("folds away the steps to add the icon by hand without the app's settings token", async () => {
        vi.spyOn(slackApi, "workspaceStatus").mockResolvedValue(
            slack({ appCreated: true, connected: true, teamName: "Team" }),
        )
        renderPage(<SlackWorkspaceIntegration workspace="default" />)
        const fold = await screen.findByRole("button", { name: "App icon" })
        expect(screen.queryByRole("link", { name: "Download icon" })).toBeNull()
        await userEvent.click(fold)
        const icon = screen.getByRole("link", { name: "Download icon" })
        expect(icon.getAttribute("href")).toBe("/icon-512.png")
        expect(icon.hasAttribute("download")).toBe(true)
        const settings = screen.getByRole("link", { name: "Open Slack’s app settings" })
        expect(settings.getAttribute("href")).toBe("/api/v1/integrations/slack/app-settings")
        expect(settings.getAttribute("target")).toBe("_blank")
        expect(screen.getByRole("img", { name: /App icon & Preview/ })).toBeTruthy()
        expect(screen.queryByRole("button", { name: "Set icon" })).toBeNull()
    })

    it("sets the icon with the token, and shows the steps by hand when Slack refuses", async () => {
        vi.spyOn(slackApi, "workspaceStatus").mockResolvedValue(
            slack({ appConnected: true, appCreated: true, connected: true, teamName: "Team" }),
        )
        const set = vi.spyOn(slackApi, "setAppIcon").mockResolvedValue()
        renderPage(<SlackWorkspaceIntegration workspace="default" />)
        await userEvent.click(await screen.findByRole("button", { name: "App icon" }))
        expect(screen.queryByRole("link", { name: "Download icon" })).toBeNull()
        await userEvent.click(screen.getByRole("button", { name: "Set icon" }))
        expect(await screen.findByText("The app in Slack has the icon now.")).toBeTruthy()
        set.mockRejectedValue(new Error("Slack takes a new icon about once a minute."))
        await userEvent.click(screen.getByRole("button", { name: "Set icon" }))
        expect((await screen.findByRole("alert")).textContent).toContain("once a minute")
        expect(screen.getByRole("link", { name: "Download icon" })).toBeTruthy()
    })

    it("says after an install why the icon was not set", async () => {
        history.replaceState(null, "", "?slackInstall=done&slackIcon=busy")
        vi.spyOn(slackApi, "workspaceStatus").mockResolvedValue(
            slack({ appConnected: true, appCreated: true, connected: true, teamName: "Team" }),
        )
        renderPage(<SlackWorkspaceIntegration workspace="default" />)
        expect((await screen.findByText(/icon wasn’t set/)).textContent).toContain(
            "only about once a minute",
        )
        history.replaceState(null, "", "/")
    })

    it("saves the app's name and command and says when Slack shows them", async () => {
        vi.spyOn(slackApi, "workspaceStatus").mockResolvedValue(slack())
        const save = vi.spyOn(slackApi, "setAppName").mockResolvedValue({
            slack: "later",
            permissionsUpdated: false,
        })
        renderPage(<SlackWorkspaceIntegration workspace="default" />)
        const name = await screen.findByLabelText("Name")
        const command = screen.getByLabelText("Command")
        expect((name as HTMLInputElement).value).toBe("kam")
        expect((command as HTMLInputElement).value).toBe("/kam")
        fireEvent.change(name, { target: { value: " Desk " } })
        fireEvent.change(command, { target: { value: " /bob " } })
        await userEvent.click(screen.getByRole("button", { name: "Save name and command" }))
        await waitFor(() =>
            expect(save).toHaveBeenCalledWith({ body: { name: "Desk", command: "/bob" } }),
        )
        expect((await screen.findByRole("status")).textContent).toContain("after Update Slack app")
    })

    it("says which command still works until the app is updated", async () => {
        vi.spyOn(slackApi, "workspaceStatus").mockResolvedValue(
            slack({ appCommand: "/bob", appliedCommand: "/kam" }),
        )
        renderPage(<SlackWorkspaceIntegration workspace="default" />)
        expect((await screen.findByText(/still has/)).textContent?.replace(/\s+/g, " ")).toContain(
            "still has /kam, and it works until you choose Update Slack app",
        )
    })
})
