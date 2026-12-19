import { screen, waitFor, within } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"
import type { GitHubIntegrationAnswer, RegisteredGitHubApp } from "@kam/api"
import { codehostsApi } from "../../shared/api/hooks/codehosts"
import { Refused } from "../../shared/lib/request"
import { renderPage } from "./components/testing"
import { GitHub } from "./GitHub"
import { GitHubAccount } from "./GitHubAccount"

const app = (change: Partial<RegisteredGitHubApp> = {}): RegisteredGitHubApp => ({
    installURL: "https://github.com/apps/kam/installations/new",
    installed: true,
    owner: "team",
    permissions: { issues: "read", pull_requests: "read", contents: "read", checks: "read" },
    repositoryAccessURL: "https://github.com/settings/installations/7",
    settingsURL: "https://github.com/settings/apps/kam",
    slug: "kam",
    ...change,
})

const integration = (change: Partial<GitHubIntegrationAnswer> = {}): GitHubIntegrationAnswer => ({
    address: "https://github.com",
    configured: true,
    installationId: 7,
    lastDelivery: null,
    lastEvent: null,
    localRelay: false,
    observedRepositoryIds: [],
    registeredApp: app(),
    webhookStatus: null,
    ...change,
})

beforeEach(() => {
    vi.spyOn(codehostsApi, "gitHubInstallationRepositories").mockResolvedValue({
        items: [{ full_name: "team/app", id: 1 }],
        next: "",
    })
})
afterEach(() => vi.restoreAllMocks())

describe("the GitHub integration", () => {
    it("says first that the App is installed, and marks the steps that are done", async () => {
        vi.spyOn(codehostsApi, "gitHubIntegration").mockResolvedValue(integration())
        vi.spyOn(codehostsApi, "gitHubAccountStatus").mockResolvedValue({
            available: true,
            linked: false,
        })
        renderPage(<GitHub workspace="default" />)
        const status = await screen.findByRole("region", { name: "Status" })
        expect(status.textContent).toContain("The GitHub App team / kam is installed.")
        expect(screen.getByText("github.com", { selector: "strong" })).toBeTruthy()
        const steps = screen.getByRole("list", { name: "Set up GitHub" })
        expect(within(steps).getByRole("heading", { name: /^Create GitHub App Done/ })).toBeTruthy()
        expect(
            within(steps).getByRole("heading", { name: "Link GitHub Personal Account" }),
        ).toBeTruthy()
        expect(await screen.findByText("team/app")).toBeTruthy()
        expect(screen.getByRole("button", { name: "Connect GitHub account" })).toBeTruthy()
    })

    it("offers the registration form while there is no App", async () => {
        vi.spyOn(codehostsApi, "gitHubIntegration").mockResolvedValue(
            integration({ configured: false, installationId: null, registeredApp: null }),
        )
        vi.spyOn(codehostsApi, "gitHubAccountStatus").mockResolvedValue({
            available: false,
            linked: false,
        })
        renderPage(<GitHub workspace="default" />)
        const form = await screen.findByRole("form", { name: "Create GitHub App" })
        // github.com unless an admin names a GitHub Enterprise server.
        expect(within(form).getByLabelText<HTMLInputElement>("GitHub address").value).toBe(
            "github.com",
        )
        expect(screen.getByText("Create the GitHub App in step 1 to install it.")).toBeTruthy()
        expect(screen.getByText("Available after the GitHub App is created.")).toBeTruthy()
    })

    it("shows only someone's own account to someone who may not manage it", async () => {
        vi.spyOn(codehostsApi, "gitHubIntegration").mockRejectedValue(new Refused(403, "Forbidden"))
        vi.spyOn(codehostsApi, "gitHubAccountStatus").mockResolvedValue({
            available: true,
            linked: true,
            login: "ada",
        })
        renderPage(<GitHub workspace="default" />)
        expect(await screen.findByRole("link", { name: "ada" })).toBeTruthy()
        expect(screen.queryByRole("list", { name: "Set up GitHub" })).toBeNull()
    })
})

describe("someone's GitHub account", () => {
    it("disconnects it and reads its state again", async () => {
        const status = vi
            .spyOn(codehostsApi, "gitHubAccountStatus")
            .mockResolvedValue({ available: true, linked: true, login: "ada" })
        const unlink = vi.spyOn(codehostsApi, "unlinkGitHubAccount").mockResolvedValue()
        renderPage(<GitHubAccount workspace="default" />)
        await userEvent.click(
            await screen.findByRole("button", { name: "Disconnect GitHub account" }),
        )
        await waitFor(() => expect(unlink).toHaveBeenCalled())
        await waitFor(() => expect(status).toHaveBeenCalledTimes(2))
    })
})
