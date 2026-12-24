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
            cost: 12.5,
            priced: 5,
        },
        {
            kind: "model",
            name: "claude-opus-5-5",
            requests: 4,
            failed: 1,
            inputTokens: 2_000_000,
            outputTokens: 500_000,
            cost: 12.5,
            priced: 5,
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
    personDailyAllowance: 2,
    personMonthlyAllowance: null,
    teamMonthlyAllowance: 50,
    usage: [],
    webMode: "off",
    webSites: [],
} as AISettingsAnswer

// The shared picker does not open in the test browser; a plain list stands in for it.
vi.mock("./components/PilotSettings/Picker", () => ({
    Picker: ({
        label,
        value,
        items,
        onChange,
    }: {
        label: string
        value: string
        items: { value: string; label: string }[]
        onChange: (value: string) => void
    }) => (
        <select aria-label={label} value={value} onChange={(event) => onChange(event.target.value)}>
            {items.map((one) => (
                <option key={one.value} value={one.value}>
                    {one.label}
                </option>
            ))}
        </select>
    ),
}))

const choose = (label: string, value: string) =>
    userEvent.selectOptions(screen.getByRole("combobox", { name: label }), value)

afterEach(() => vi.restoreAllMocks())

describe("Pilot's numbers", () => {
    it("shows the totals first, and what people wanted from Slack", async () => {
        vi.spyOn(pilotApi, "numbers").mockResolvedValue(numbers)
        vi.spyOn(pilotApi, "numbersByPerson").mockResolvedValue({ items: [], next: "" })
        vi.spyOn(pilotApi, "aISettings").mockResolvedValue(settings)
        renderPage(<PilotNumbers />)
        await screen.findByText("By model")
        const tile = screen.getAllByText("Tokens").find((one) => one.tagName === "DT")!
        expect(within(tile.parentElement!).getByText("2.5M tokens")).toBeTruthy()
        const cost = screen.getAllByText("Cost").find((one) => one.tagName === "DT")!
        expect(within(cost.parentElement!).getByText("$12.50")).toBeTruthy()
        expect(screen.getByText("By model")).toBeTruthy()
        expect(screen.getByRole("cell", { name: "Private chats" })).toBeTruthy()
        expect(screen.getByText("Add a comment")).toBeTruthy()
    })

    it("asks again with each filter that is chosen", async () => {
        const asked = vi.spyOn(pilotApi, "numbers").mockResolvedValue(numbers)
        vi.spyOn(pilotApi, "numbersByPerson").mockResolvedValue({ items: [], next: "" })
        vi.spyOn(pilotApi, "aISettings").mockResolvedValue(settings)
        renderPage(<PilotNumbers />)
        await screen.findByText("By model")
        await choose("Model", "claude-opus-5-5")
        await waitFor(() =>
            expect(asked).toHaveBeenLastCalledWith(
                { days: 30, model: "claude-opus-5-5" },
                expect.anything(),
            ),
        )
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
                        personDailyAllowance: 2,
                        personMonthlyAllowance: undefined,
                        teamMonthlyAllowance: 50,
                        keepUnclear: true,
                    },
                },
                expect.anything(),
            ),
        )
    })
})
