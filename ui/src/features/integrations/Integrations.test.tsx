import { screen, waitFor, within } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"
import type { DeliveryStatusRow } from "@kam/api"
import { codehostsApi } from "../../shared/api/hooks/codehosts"
import { inboxApi } from "../../shared/api/hooks/inbox"
import { pilotApi } from "../../shared/api/hooks/pilot"
import { settingsApi } from "../../shared/api/hooks/settings"
import type { Me } from "../../shared/lib/me"
import { renderPage } from "./components/testing"
import { Directory, PushDevice, WebPush } from "./Integrations"

const delivery = (change: Partial<DeliveryStatusRow> = {}) => ({
    settings: {
        contact: "admin@example.com",
        github: true,
        publicKey: "key",
        push: true,
        registered: false,
        slack: false,
        ...change,
    },
})

const me = (permissions: string[]): Me => ({
    instance: "",
    email: "ada@example.com",
    id: "p1",
    mustLink: false,
    name: "Ada",
    permissions,
    role: "",
    signOutAt: "",
    timeZone: "UTC",
})

beforeEach(() => {
    vi.spyOn(settingsApi, "integrationErrors").mockResolvedValue({ items: [], next: "" })
    vi.spyOn(codehostsApi, "listCodeHostAccounts").mockResolvedValue({ items: [], next: "" })
})
afterEach(() => vi.restoreAllMocks())

describe("the integrations", () => {
    it("lists each one with whether it is active as an icon, and each AI provider on its own for those who manage AI", async () => {
        vi.spyOn(inboxApi, "getDelivery").mockResolvedValue(delivery())
        vi.spyOn(pilotApi, "listAIProviders").mockResolvedValue({ items: [], next: "" })
        renderPage(<Directory workspace="default" me={me(["*"])} />)
        const list = await screen.findByRole("list", { name: "Integrations" })
        const github = within(list).getByRole("link", { name: /GitHub/ })
        expect(github.getAttribute("href")).toBe("/settings/integrations/github")
        expect(within(github).getByRole("img", { name: "Active" })).toBeTruthy()
        const slack = within(list).getByRole("link", { name: /Slack/ })
        expect(within(slack).getByRole("img", { name: "Inactive" })).toBeTruthy()
        for (const [name, kind] of [
            ["Claude", "claude"],
            ["OpenAI", "openai"],
            ["OpenRouter", "openrouter"],
        ]) {
            const link = within(list).getByRole("link", { name: new RegExp(name) })
            expect(link.getAttribute("href")).toBe("/settings/integrations/" + kind)
        }
    })

    it("leaves AI providers out for someone who may not manage AI", async () => {
        vi.spyOn(inboxApi, "getDelivery").mockResolvedValue(delivery())
        renderPage(<Directory workspace="default" me={me([])} />)
        const list = await screen.findByRole("list", { name: "Integrations" })
        expect(within(list).queryByRole("link", { name: /Claude|OpenAI|OpenRouter/ })).toBeNull()
    })
})

describe("web push", () => {
    it("saves whether it is on and the contact address", async () => {
        vi.spyOn(inboxApi, "getDelivery").mockResolvedValue(delivery())
        const save = vi.spyOn(inboxApi, "setDelivery").mockResolvedValue()
        renderPage(<WebPush />)
        await userEvent.click(await screen.findByRole("checkbox", { name: /Use web push/ }))
        await userEvent.click(screen.getByRole("button", { name: "Save changes" }))
        await waitFor(() =>
            expect(save).toHaveBeenCalledWith({
                body: { provider: "web", enabled: false, contact: "admin@example.com" },
            }),
        )
        expect(await screen.findByRole("status")).toHaveProperty("textContent", "Saved")
    })

    it("says on someone's browser when the workspace has it off, and offers nothing to press", async () => {
        vi.spyOn(inboxApi, "getDelivery").mockResolvedValue(delivery({ push: false }))
        renderPage(<PushDevice workspace="default" />)
        expect(await screen.findByText("Disabled in workspace integrations.")).toBeTruthy()
        expect(screen.queryByRole("button")).toBeNull()
    })
})
