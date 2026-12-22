import { screen, waitFor } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { afterEach, describe, expect, it, vi } from "vitest"
import type { AIProvider, AISettingsAnswer } from "@kam/api"
import { pilotApi } from "../../shared/api/hooks/pilot"
import { renderPage } from "../integrations/components/testing"
import { PilotSettings } from "./PilotSettings"
import { ProviderSettings } from "./components/PilotSettings/ProviderSettings"

const settings = (change: Partial<AISettingsAnswer> = {}) =>
    ({
        archivedDays: 90,
        enabled: true,
        hasProvider: true,
        keepUnclear: false,
        monthlyTokens: 50_000_000,
        personDailyTokens: 2_000_000,
        usage: [{ tokens: 1_250_000 }],
        webMode: "off",
        webSites: [],
        ...change,
    }) as AISettingsAnswer

const claude = (change: Partial<AIProvider> = {}): AIProvider => ({
    enabled: true,
    failedAt: null,
    failure: "",
    keyHint: "abcd",
    kind: "claude",
    model: "claude-opus-5-5",
    ...change,
})

afterEach(() => vi.restoreAllMocks())

describe("Pilot's settings", () => {
    it("says first which provider answers and how many tokens are used", async () => {
        vi.spyOn(pilotApi, "aISettings").mockResolvedValue(settings())
        vi.spyOn(pilotApi, "listAIProviders").mockResolvedValue({ items: [claude()], next: "" })
        renderPage(<PilotSettings />)
        const status = await screen.findByRole("region", { name: "Status" })
        await waitFor(() => expect(status.textContent).toContain("Pilot answers with Claude"))
        expect(status.textContent).toContain("1.3M tokens of 50M tokens used this month")
        expect(screen.getByRole("img", { name: "On" })).toBeTruthy()
        expect(screen.queryByRole("combobox", { name: /Websites that Pilot/ })).toBeNull()
    })

    it("shows the steps while there is no provider", async () => {
        vi.spyOn(pilotApi, "aISettings").mockResolvedValue(settings({ hasProvider: false }))
        vi.spyOn(pilotApi, "listAIProviders").mockResolvedValue({ items: [], next: "" })
        renderPage(<PilotSettings />)
        expect(await screen.findByRole("list", { name: "Set up Pilot" })).toBeTruthy()
        expect(screen.getByRole("switch")).toHaveProperty("disabled", true)
    })

    it("keeps the websites in the form of the limits when they are folded away", async () => {
        vi.spyOn(pilotApi, "aISettings").mockResolvedValue(settings({ webMode: "any" }))
        vi.spyOn(pilotApi, "listAIProviders").mockResolvedValue({ items: [claude()], next: "" })
        const save = vi.spyOn(pilotApi, "saveAISettings").mockResolvedValue()
        renderPage(<PilotSettings />)
        await userEvent.click(await screen.findByRole("button", { name: "Save changes" }))
        await waitFor(() =>
            expect(save).toHaveBeenCalledWith(
                {
                    body: expect.objectContaining({
                        personDailyTokens: 2_000_000,
                        monthlyTokens: 50_000_000,
                        webMode: "any",
                    }),
                },
                expect.anything(),
            ),
        )
    })

    it("tells on a provider's page what failed, with its actions below", async () => {
        vi.spyOn(pilotApi, "listAIProviders").mockResolvedValue({
            items: [claude({ failure: "balance" })],
            next: "",
        })
        renderPage(<ProviderSettings kind="claude" />)
        const status = await screen.findByRole("region", { name: "Status" })
        expect(status.textContent).toContain("Claude has a problem")
        expect(status.textContent).toContain("There is no balance left")
        expect(screen.getByRole("button", { name: "Remove" })).toBeTruthy()
    })
})
