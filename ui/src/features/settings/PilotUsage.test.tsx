import { screen, waitFor, within } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { afterEach, describe, expect, it, vi } from "vitest"
import type { PilotUsageAnswer } from "@kam/api"
import { pilotApi } from "../../shared/api/hooks/pilot"
import { renderPage } from "../integrations/components/testing"
import { PilotUsage } from "./PilotUsage"

const numbers = {
    by: [
        {
            kind: "surface",
            name: "chat",
            requests: 4,
            failed: 1,
            inputTokens: 2_000_000,
            outputTokens: 500_000,
            cost: 12.5,
            priced: 5,
        },
        {
            kind: "surface",
            name: "reminder",
            requests: 1,
            failed: 0,
            inputTokens: 1000,
            outputTokens: 100,
            cost: 0.1,
            priced: 1,
        },
        {
            kind: "role",
            name: "collector",
            requests: 2,
            failed: 0,
            inputTokens: 3000,
            outputTokens: 300,
            cost: 0.2,
            priced: 2,
        },
        {
            kind: "question",
            name: "investigation",
            requests: 1,
            failed: 0,
            inputTokens: 3000,
            outputTokens: 300,
            cost: 0.2,
            priced: 1,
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
    sessions: [
        { topic: "place", name: "Slack", count: 4 },
        { topic: "session", name: "sub sessions", count: 2 },
        { topic: "lookup", name: "advisor", count: 3 },
        { topic: "answer", name: "cut_off", count: 1 },
        { topic: "action", name: "direct", count: 5 },
    ],
    counts: [
        { topic: "conversation:slack", name: "understood", count: 3 },
        { topic: "conversation:slack", name: "unsure", count: 1 },
        { topic: "request", name: "comment", count: 2 },
    ],
    daily: [
        { day: "2026-12-14", requests: 3, failed: 1, tokens: 2_000_000 },
        { day: "2026-12-15", requests: 1, failed: 0, tokens: 500_000 },
    ],
    notes: [],
    ratings: [],
} as PilotUsageAnswer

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
        vi.spyOn(pilotApi, "pilotUsage").mockResolvedValue(numbers)
        vi.spyOn(pilotApi, "pilotUsageByPerson").mockResolvedValue({ items: [], next: "" })
        renderPage(<PilotUsage />)
        await screen.findByText("By model")
        const tile = screen.getAllByText("Tokens").find((one) => one.tagName === "DT")!
        expect(within(tile.parentElement!).getByText("2.5M")).toBeTruthy()
        const cost = screen.getAllByText("Cost").find((one) => one.tagName === "DT")!
        expect(within(cost.parentElement!).getByText("$12.50")).toBeTruthy()
        expect(screen.getByText("By model")).toBeTruthy()
        expect(screen.getByRole("cell", { name: "Chats" })).toBeTruthy()
        expect(screen.getByRole("cell", { name: "Reminders" })).toBeTruthy()
        expect(screen.getByRole("cell", { name: "Collectors" })).toBeTruthy()
        expect(screen.getByRole("cell", { name: "Investigation" })).toBeTruthy()
        expect(screen.getByText("Add a comment")).toBeTruthy()
    })

    it("counts how sessions went, by place, model list, ending and action", async () => {
        vi.spyOn(pilotApi, "pilotUsage").mockResolvedValue(numbers)
        renderPage(<PilotUsage />)
        const table = (await screen.findByText("By place")).closest("table")!
        expect(within(table).getByText("Slack")).toBeTruthy()
        expect(screen.getByText("Advisor models")).toBeTruthy()
        expect(screen.getByText("Cut off")).toBeTruthy()
        expect(screen.getByText("Done directly")).toBeTruthy()
    })

    it("asks again with each filter that is chosen", async () => {
        const asked = vi.spyOn(pilotApi, "pilotUsage").mockResolvedValue(numbers)
        vi.spyOn(pilotApi, "pilotUsageByPerson").mockResolvedValue({ items: [], next: "" })
        renderPage(<PilotUsage />)
        await screen.findByText("By model")
        await choose("Model", "claude-opus-5-5")
        await waitFor(() =>
            expect(asked).toHaveBeenLastCalledWith(
                { days: 30, model: "claude-opus-5-5" },
                expect.anything(),
            ),
        )
    })
})
