import { screen, waitFor } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"
import type { Account, AISettingsAnswer, TaskSetting } from "@kam/api"
import { aiApi } from "../../shared/api/hooks/ai"
import { pilotApi } from "../../shared/api/hooks/pilot"
import { AIProvider } from "../integrations/components/AIProvider"
import { renderPage } from "../integrations/components/testing"
import { PilotSettings } from "./PilotSettings"

const settings = (change: Partial<AISettingsAnswer> = {}) =>
    ({
        archivedDays: 90,
        enabled: true,
        hasProvider: true,
        personDailyAllowance: 2,
        personMonthlyAllowance: null,
        teamMonthlyAllowance: 50,
        usage: [{ calls: 3, cost: 12.5, name: "Ada", tokens: 1_000 }],
        webMode: "off",
        webSites: [],
        ...change,
    }) as AISettingsAnswer

const task = (name: TaskSetting["task"], used = true) =>
    ({
        task: name,
        models: [],
        uses: used ? [{ model: "claude-opus-5-5" }] : [],
    }) as unknown as TaskSetting

const account = (change: Partial<Account> = {}): Account => ({
    allModels: true,
    enabled: true,
    failedAt: null,
    failure: "",
    id: "a1",
    keyHint: "abcd",
    models: [],
    name: "Main",
    provider: "anthropic",
    ...change,
})

beforeEach(() => {
    vi.spyOn(pilotApi, "taskModels").mockResolvedValue({
        available: [],
        tasks: [task("chat"), task("main"), task("collector"), task("advisor")],
    })
    vi.spyOn(aiApi, "listAccounts").mockResolvedValue({ items: [account()], next: "" })
    vi.spyOn(aiApi, "listModels").mockResolvedValue({ items: [], next: "" })
})
afterEach(() => vi.restoreAllMocks())

describe("Pilot's settings", () => {
    it("says first whether Pilot is on and what was spent of the allowance", async () => {
        vi.spyOn(pilotApi, "aISettings").mockResolvedValue(settings())
        renderPage(<PilotSettings />)
        const status = await screen.findByRole("region", { name: "Status" })
        await waitFor(() => expect(status.textContent).toContain("Pilot is on"))
        expect(status.textContent).toContain("$12.50 of $50.00 spent this month")
        expect(status.textContent).toContain("$2.00 per person a day")
    })

    it("names the questions that have no model", async () => {
        vi.spyOn(pilotApi, "aISettings").mockResolvedValue(settings())
        vi.spyOn(pilotApi, "taskModels").mockResolvedValue({
            available: [],
            tasks: [
                task("chat"),
                task("main", false),
                task("collector", false),
                task("advisor", false),
            ],
        })
        renderPage(<PilotSettings />)
        const status = await screen.findByRole("region", { name: "Status" })
        await waitFor(() =>
            expect(status.textContent).toContain("No model can answer for other questions."),
        )
        expect(status.textContent).not.toContain("advisor")
    })

    it("shows the steps while there is no account", async () => {
        vi.spyOn(pilotApi, "aISettings").mockResolvedValue(settings({ hasProvider: false }))
        renderPage(<PilotSettings />)
        expect(await screen.findByRole("list", { name: "Set up Pilot" })).toBeTruthy()
        expect(screen.getByRole("switch")).toHaveProperty("disabled", true)
    })

    it("saves the allowances, empty as no limit", async () => {
        vi.spyOn(pilotApi, "aISettings").mockResolvedValue(settings({ webMode: "any" }))
        const save = vi.spyOn(pilotApi, "saveAISettings").mockResolvedValue()
        renderPage(<PilotSettings />)
        await userEvent.click(await screen.findByRole("button", { name: "Save changes" }))
        await waitFor(() =>
            expect(save).toHaveBeenCalledWith(
                {
                    body: expect.objectContaining({
                        personDailyAllowance: 2,
                        teamMonthlyAllowance: 50,
                        webMode: "any",
                    }),
                },
                expect.anything(),
            ),
        )
        expect(save.mock.calls[0][0].body.personMonthlyAllowance).toBeUndefined()
    })
})

describe("an AI provider's page", () => {
    it("says when no account works, with each account's state", async () => {
        vi.spyOn(aiApi, "listAccounts").mockResolvedValue({
            items: [account({ failure: "balance" })],
            next: "",
        })
        renderPage(<AIProvider kind="anthropic" />)
        const status = await screen.findByRole("region", { name: "Status" })
        expect(status.textContent).toContain("No account of Anthropic works")
        expect(screen.getByRole("img", { name: "Has a problem" })).toBeTruthy()
    })
})
