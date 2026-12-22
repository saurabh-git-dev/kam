import { screen, waitFor, within } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { afterEach, describe, expect, it, vi } from "vitest"
import type { AISettingsAnswer, NumbersAnswer } from "@kam/api"
import { pilotApi } from "../../shared/api/hooks/pilot"
import { renderPage } from "../integrations/components/testing"
import { PilotNumbers } from "./PilotNumbers"

const numbers = {
    by: [
        {
            kind: "feature",
            name: "chat",
            requests: 4,
            failed: 1,
            inputTokens: 2_000_000,
            outputTokens: 500_000,
            cost: 0,
            priced: 0,
        },
        {
            kind: "provider",
            name: "openrouter",
            requests: 1,
            failed: 0,
            inputTokens: 1_000,
            outputTokens: 100,
            cost: 0.0123,
            priced: 1,
        },
        {
            kind: "provider",
            name: "claude",
            requests: 3,
            failed: 1,
            inputTokens: 1_999_000,
            outputTokens: 499_900,
            cost: 0,
            priced: 0,
        },
    ],
    counts: [
        { topic: "slack", name: "understood", count: 3 },
        { topic: "slack", name: "unsure", count: 1 },
        { topic: "request", name: "comment", count: 2 },
    ],
    daily: [
        { day: "2026-12-14", requests: 3, failed: 1, tokens: 2_000_000 },
        { day: "2026-12-15", requests: 1, failed: 0, tokens: 500_000 },
    ],
    notes: [],
    ratings: [],
    unclear: [{ body: "pilot do the thing", createdAt: "2026-12-15T10:00:00Z" }],
} as NumbersAnswer

const settings = {
    archivedDays: 90,
    enabled: true,
    hasProvider: true,
    keepUnclear: false,
    monthlyTokens: 50_000_000,
    personDailyTokens: 2_000_000,
    usage: [],
    webMode: "off",
    webSites: [],
} as AISettingsAnswer

afterEach(() => vi.restoreAllMocks())

describe("Pilot's numbers", () => {
    it("shows the totals first, and what people wanted from Slack", async () => {
        vi.spyOn(pilotApi, "numbers").mockResolvedValue(numbers)
        vi.spyOn(pilotApi, "numbersByPerson").mockResolvedValue({ items: [], next: "" })
        vi.spyOn(pilotApi, "aISettings").mockResolvedValue(settings)
        renderPage(<PilotNumbers />)
        await screen.findByText("Private chats")
        const tile = screen.getAllByText("Tokens").find((one) => one.tagName === "DT")!
        expect(within(tile.parentElement!).getByText("2.5M tokens")).toBeTruthy()
        const cost = screen.getAllByText("Reported cost").find((one) => one.tagName === "DT")!
        expect(within(cost.parentElement!).getByText("$0.01")).toBeTruthy()
        expect(screen.getByText("By provider")).toBeTruthy()
        expect(screen.getByText("Private chats")).toBeTruthy()
        expect(screen.getByText("Add a comment")).toBeTruthy()
    })

    it("keeps the messages it did not understand folded away, and keeps them when asked", async () => {
        vi.spyOn(pilotApi, "numbers").mockResolvedValue(numbers)
        vi.spyOn(pilotApi, "numbersByPerson").mockResolvedValue({ items: [], next: "" })
        vi.spyOn(pilotApi, "aISettings").mockResolvedValue(settings)
        const save = vi.spyOn(pilotApi, "saveAISettings").mockResolvedValue()
        renderPage(<PilotNumbers />)
        const fold = await screen.findByRole("button", {
            name: "Messages that Pilot did not understand (1)",
        })
        expect(screen.queryByText("pilot do the thing")).toBeNull()
        await userEvent.click(fold)
        expect(screen.getByText("pilot do the thing")).toBeTruthy()
        await userEvent.click(await screen.findByRole("switch"))
        await waitFor(() =>
            expect(save).toHaveBeenCalledWith(
                {
                    body: {
                        enabled: true,
                        personDailyTokens: 2_000_000,
                        monthlyTokens: 50_000_000,
                        keepUnclear: true,
                    },
                },
                expect.anything(),
            ),
        )
    })
})
