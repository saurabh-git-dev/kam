import { screen, waitFor, within } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"
import type { CodeHostLogin, CodeHostSettings } from "@kam/api"
import { codehostsApi } from "../../shared/api/hooks/codehosts"
import { settingsApi } from "../../shared/api/hooks/settings"
import { CodeHosts } from "./CodeHosts"
import { renderPage } from "./components/testing"

const host = (change: Partial<CodeHostSettings> = {}): CodeHostSettings => ({
    address: "https://gitlab.example.com",
    id: "h1",
    kind: "gitlab",
    lastRejectedAt: null,
    login: "kam-bot",
    name: "Our GitLab",
    repositories: [
        { id: 1, lastEvent: null, lastEventAt: null, name: "team/app", projects: 2 },
        { id: 2, lastEvent: null, lastEventAt: null, name: "team/old", projects: 0 },
    ],
    ...change,
})

const account = (change: Partial<CodeHostLogin> = {}): CodeHostLogin => ({
    address: "https://gitlab.example.com",
    id: "h1",
    kind: "gitlab",
    login: "ada",
    name: "Our GitLab",
    ...change,
})

beforeEach(() => {
    vi.spyOn(settingsApi, "integrationErrors").mockResolvedValue({ items: [], next: "" })
})
afterEach(() => vi.restoreAllMocks())

describe("code hosts", () => {
    it("shows the steps while nothing of the family is connected", async () => {
        vi.spyOn(codehostsApi, "listCodeHosts").mockResolvedValue({ items: [], next: "" })
        vi.spyOn(codehostsApi, "listCodeHostAccounts").mockResolvedValue({ items: [], next: "" })
        renderPage(<CodeHosts admin family="gitlab" />)
        const status = await screen.findByRole("region", { name: "Status" })
        expect(status.textContent).toContain("Nothing is connected yet.")
        expect(screen.getByRole("list", { name: "Connect GitLab" })).toBeTruthy()
    })

    it("lists the connected hosts after what is connected, and leaves out the other family", async () => {
        vi.spyOn(codehostsApi, "listCodeHosts").mockResolvedValue({
            items: [host(), host({ id: "h2", kind: "gitea", name: "Our Gitea" })],
            next: "",
        })
        vi.spyOn(codehostsApi, "listCodeHostAccounts").mockResolvedValue({ items: [], next: "" })
        renderPage(<CodeHosts admin family="gitlab" />)
        const status = await screen.findByRole("region", { name: "Status" })
        expect(status.textContent).toContain("1 host connected")
        const hosts = screen.getByRole("list", { name: "Hosts" })
        expect(hosts.textContent).toContain("GitLab · 2 repositories")
        expect(hosts.textContent).not.toContain("Our Gitea")
    })

    it("unlinks someone's own account with its icon button", async () => {
        vi.spyOn(codehostsApi, "listCodeHostAccounts").mockResolvedValue({
            items: [account(), account({ id: "h2", login: "", name: "Other" })],
            next: "",
        })
        const unlink = vi.spyOn(codehostsApi, "unlinkCodeHostAccount").mockResolvedValue()
        renderPage(<CodeHosts admin={false} />)
        expect(await screen.findByRole("img", { name: "Not linked" })).toBeTruthy()
        expect(screen.getByRole("button", { name: "Link account" })).toBeTruthy()
        await userEvent.click(screen.getByRole("button", { name: "Unlink Our GitLab" }))
        await waitFor(() => expect(unlink).toHaveBeenCalledWith({ host: "h1" }))
    })

    it("opens the form of a token for linking an account", async () => {
        vi.spyOn(codehostsApi, "listCodeHostAccounts").mockResolvedValue({
            items: [account({ login: "" })],
            next: "",
        })
        const link = vi.spyOn(codehostsApi, "linkCodeHostAccount").mockResolvedValue()
        renderPage(<CodeHosts admin={false} family="gitlab" />)
        await userEvent.click(await screen.findByRole("button", { name: "Link account" }))
        const field = screen.getByLabelText(/Access token/)
        await userEvent.type(field, "glpat-1")
        const form = field.closest("form")!
        await userEvent.click(within(form).getByRole("button", { name: "Link" }))
        await waitFor(() => expect(link).toHaveBeenCalled())
    })
})
