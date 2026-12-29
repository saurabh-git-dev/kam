import { screen, waitFor, within } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"
import type { WorkspaceStatusAnswer } from "@kam/api"
import { slackApi } from "../../../../shared/api/hooks/slack"
import { ConfirmDialog } from "../../../../shared/components/Confirm"
import { SlackWorkspaceIntegration } from "../../SlackWorkspaceIntegration"
import { renderPage } from "../testing"

const slack = (change: Partial<WorkspaceStatusAnswer>): WorkspaceStatusAnswer => ({
    appConnected: false,
    appCreated: false,
    appName: "kam",
    appCommand: "/kam",
    connected: false,
    ownIcon: false,
    createAppURL: "https://api.slack.com/apps?new_app=1",
    publicEndpoints: true,
    ...change,
})

const open = (status: WorkspaceStatusAnswer) => {
    vi.spyOn(slackApi, "workspaceStatus").mockResolvedValue(status)
    renderPage(
        <>
            <SlackWorkspaceIntegration workspace="default" />
            <ConfirmDialog />
        </>,
    )
}

const question = async (title: string) =>
    (await screen.findByText(title)).closest<HTMLElement>("[role=alertdialog]")!

beforeEach(() => {
    vi.spyOn(slackApi, "accountStatus").mockResolvedValue({ available: false })
})
afterEach(() => vi.restoreAllMocks())

describe("a Slack workspace that is kept", () => {
    it("says that disconnecting keeps linked threads and accounts", async () => {
        const disconnect = vi.spyOn(slackApi, "disconnectWorkspace").mockResolvedValue()
        open(slack({ appCreated: true, connected: true, teamName: "Acme" }))
        await userEvent.click(await screen.findByRole("button", { name: "Disconnect" }))
        const dialog = await question("Disconnect Slack?")
        expect(dialog.textContent).toContain("Linked threads and people’s linked accounts are kept")
        await userEvent.click(within(dialog).getByText("Disconnect").closest("button")!)
        await waitFor(() => expect(disconnect).toHaveBeenCalled())
    })

    it("says what is kept while disconnected, and removes it only after asking", async () => {
        const remove = vi.spyOn(slackApi, "removeWorkspace").mockResolvedValue()
        open(slack({ kept: { teamName: "Acme", threads: 14, accounts: 9 } }))
        expect(
            await screen.findByText(
                "Last connected to Acme. Connect it again to keep 14 linked threads and 9 linked accounts.",
            ),
        ).toBeTruthy()
        await userEvent.click(screen.getByRole("button", { name: "Remove Slack data" }))
        const dialog = await question("Remove Slack data?")
        expect(dialog.textContent).toContain("14 linked threads are unlinked from their work items")
        expect(dialog.textContent).toContain("9 linked accounts are removed")
        await userEvent.click(within(dialog).getByText("Remove Slack data").closest("button")!)
        await waitFor(() => expect(remove).toHaveBeenCalled())
    })

    it("names both workspaces before another one replaces it, and can keep the old one", async () => {
        const replace = vi.spyOn(slackApi, "replaceWorkspace").mockResolvedValue()
        const held = { keptTeam: "Acme", newTeam: "Beta", threads: 1, accounts: 2 }
        open(slack({ appCreated: true, kept: { teamName: "Acme", threads: 1, accounts: 2 }, held }))
        await userEvent.click(await screen.findByRole("button", { name: "Replace Acme…" }))
        let dialog = await question("Replace Acme with Beta?")
        expect(dialog.textContent).toContain("1 linked thread is unlinked from its work item")
        expect(dialog.textContent).toContain("2 linked accounts are removed")
        await userEvent.click(within(dialog).getByText("Connect Beta").closest("button")!)
        await waitFor(() => expect(replace).toHaveBeenCalledWith({ body: { replace: true } }))

        await userEvent.click(screen.getByRole("button", { name: "Replace Acme…" }))
        dialog = await question("Replace Acme with Beta?")
        await userEvent.click(within(dialog).getByText("Keep Acme").closest("button")!)
        await waitFor(() => expect(replace).toHaveBeenCalledWith({ body: { replace: false } }))
    })
})
