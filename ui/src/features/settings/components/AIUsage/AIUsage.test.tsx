import { render, screen, waitFor, within } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { afterEach, describe, expect, it, vi } from "vitest"
import type { AIUsageTotalsRow, UsageAnswer } from "@kam/api"
import { aiApi } from "../../../../shared/api/hooks/ai"
import { renderPage } from "../../../integrations/components/testing"
import { AIUsage } from "."
import { TokenTypes } from "./TokenTypes"

const totals = (change: Partial<AIUsageTotalsRow> = {}): AIUsageTotalsRow => ({
    cacheReadCost: 0.5,
    cacheReadTokens: 1_000_000,
    cacheSavings: 4.5,
    cacheWriteCost: 0,
    cacheWriteTokens: 0,
    calls: 10,
    cost: 20,
    failed: 1,
    freshCost: 9.5,
    freshTokens: 1_900_000,
    outputCost: 10,
    outputTokens: 400_000,
    toolCost: 0,
    webSearches: 0,
    webFetches: 0,
    timedMs: 10_000,
    timedOutput: 500,
    unpriced: 2,
    unreported: 0,
    ...change,
})

const usage: UsageAnswer = {
    totals: totals(),
    previous: totals({ cost: 10, calls: 5 }),
    daily: [
        { day: "2026-12-23", calls: 4, tokens: 1_000_000, cost: 8 },
        { day: "2026-12-24", calls: 6, tokens: 2_300_000, cost: 12 },
    ],
    groups: [
        {
            kind: "model",
            provider: "anthropic",
            key: "anthropic/claude-opus-5-5",
            label: "Claude Opus 5.5",
            calls: 10,
            failed: 1,
            inputTokens: 2_900_000,
            outputTokens: 400_000,
            cost: 20,
        },
        {
            kind: "account",
            provider: "anthropic",
            key: "",
            label: "",
            calls: 10,
            failed: 1,
            inputTokens: 2_900_000,
            outputTokens: 400_000,
            cost: 20,
        },
    ],
    calls: [],
    choices: [
        { kind: "provider", key: "anthropic", label: "anthropic", provider: "anthropic" },
        { kind: "model", key: "claude-opus-5-5", label: "claude-opus-5-5", provider: "anthropic" },
    ],
}

// The shared picker does not open in the test browser; a plain list stands in for it.
vi.mock("../PilotSettings/Picker", () => ({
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

describe("AI usage", () => {
    it("shows the totals against the time before, and calls without a price", async () => {
        vi.spyOn(aiApi, "usage").mockResolvedValue(usage)
        renderPage(<AIUsage />)
        const totalsPart = await screen.findByRole("region", { name: "Totals" })
        expect(totalsPart.textContent).toContain("$20.00")
        expect(totalsPart.textContent).toContain("+100% on the 30 days before")
        expect(totalsPart.textContent).toContain("2 calls had a model without a price")
        expect(screen.getByText("Claude Opus 5.5")).toBeTruthy()
    })

    it("names a removed account, and asks again for one provider", async () => {
        const asked = vi.spyOn(aiApi, "usage").mockResolvedValue(usage)
        renderPage(<AIUsage />)
        await screen.findByRole("region", { name: "Totals" })
        await choose("Break down", "account")
        expect(screen.getByText("A removed account")).toBeTruthy()
        await choose("Provider", "anthropic")
        await waitFor(() =>
            expect(asked).toHaveBeenLastCalledWith(
                { days: 30, provider: "anthropic" },
                expect.anything(),
            ),
        )
    })
    it("marks each call's outcome, and opens what the provider said of a failure", async () => {
        const call = {
            id: 1,
            createdAt: "2026-12-24T06:48:39Z",
            provider: "anthropic",
            model: "claude-haiku-4-5-20251001",
            modelName: "Claude Haiku 4.5",
            account: "Default",
            effort: "",
            failure: "",
            inputTokens: null,
            outputTokens: null,
            cacheReadTokens: null,
            cacheWriteTokens: null,
            cost: null,
            durationMs: 900,
            webSearches: 0,
            webFetches: 0,
        }
        vi.spyOn(aiApi, "usage").mockResolvedValue({
            ...usage,
            calls: [
                { ...call, status: "failed", failureDetail: "status 400 req_011" },
                {
                    ...call,
                    id: 2,
                    status: "done",
                    failureDetail: "",
                    inputTokens: 28_233,
                    cost: 0.001,
                    effort: "medium",
                    webSearches: 2,
                    webFetches: 1,
                },
            ],
        })
        renderPage(<AIUsage />)
        const calls = await screen.findByRole("region", { name: "Newest calls" })
        expect(calls.textContent).toContain("28.2K")
        expect(calls.textContent).not.toContain("tokens")
        // An icon marks the account and the effort, and a screen reader hears what each is.
        expect(calls.textContent).toContain("Account: Default")
        expect(calls.textContent).toContain("Effort: Medium")
        // The tools column counts them, and names each one for a screen reader and on hover.
        expect(within(calls).getByLabelText("Web search: 2, Web page read: 1").textContent).toBe(
            "3",
        )
        expect(screen.getByText("Done")).toBeTruthy()
        await userEvent.click(screen.getByRole("button", { name: "Failed" }))
        const dialog = await screen.findByRole("dialog", { hidden: true })
        expect(dialog.textContent).toContain("status 400 req_011")
    })

    it("lists the web searches and pages with their cost, only when there were some", () => {
        const { unmount } = render(<TokenTypes totals={totals()} />)
        expect(screen.queryByRole("table", { name: "Tool calls" })).toBeNull()
        unmount()
        render(<TokenTypes totals={totals({ webSearches: 2, webFetches: 1, toolCost: 0.02 })} />)
        const tools = screen.getByRole("table", { name: "Tool calls" })
        expect(within(tools).getByRole("row", { name: /Web searches 2/ })).toBeTruthy()
        expect(within(tools).getByRole("row", { name: /Web pages read 1/ })).toBeTruthy()
        expect(tools.textContent).toContain("$0.02")
    })
})
