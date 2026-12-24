import type { Available, Entry, ShowChatAnswer } from "@kam/api"
import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { act, render, renderHook, screen } from "@testing-library/react"
import { afterEach, describe, expect, it } from "vitest"
import { useChatModel } from "../../hooks/useChatModel"
import { ContextMeter } from "./ContextMeter"
import { Answer, SummaryMarker } from "./Message"
import { ModelPicker } from "./ModelPicker"

const model = (id: string, name: string, provider = "anthropic", effortLevels: string[] = []) =>
    ({ id, name, provider, model: id, contextWindow: 1000, effortLevels }) as unknown as Available

const opus = model("opus", "Claude Opus", "anthropic", ["low", "high"])
const gpt = model("gpt", "GPT", "openai")

afterEach(() => localStorage.clear())

describe("the model of a chat", () => {
    it("keeps the chat's own model, else the last pick, else the setting, and only what can answer", () => {
        const chat = { model: "gpt", effort: "" } as ShowChatAnswer
        const setting = { model: "opus", effort: "high" }
        expect(
            renderHook(() => useChatModel([opus, gpt], setting, chat, "c1")).result.current.choice,
        ).toEqual({ model: "gpt", effort: "" })
        expect(
            renderHook(() => useChatModel([opus, gpt], setting, undefined, "new")).result.current
                .choice,
        ).toEqual(setting)

        const { result } = renderHook(() => useChatModel([opus, gpt], setting, chat, "c1"))
        act(() => result.current.pick({ model: "opus", effort: "low" }))
        expect(result.current.changed).toBe(true)
        // A new chat starts with the last pick, which the browser keeps.
        expect(
            renderHook(() => useChatModel([opus, gpt], setting, undefined, "new")).result.current
                .choice,
        ).toEqual({ model: "opus", effort: "low" })
        // A model that is gone is not offered.
        expect(
            renderHook(() => useChatModel([gpt], setting, undefined, "new")).result.current.choice,
        ).toBeNull()
    })

    it("shows the provider's mark with the model, and the effort with its bars", () => {
        const chosen = {
            choice: { model: "opus", effort: "high" },
            model: opus,
            changed: false,
            pick: () => {},
        }
        render(<ModelPicker models={[opus, gpt]} chosen={chosen} />)
        const picked = screen.getByRole("combobox", { name: "Model" })
        expect(picked.textContent).toContain("Claude Opus")
        expect(picked.querySelector("svg")).toBeTruthy()
        expect(screen.getByRole("combobox", { name: "Effort" }).textContent).toContain("High")
    })

    it("shows how full the chat is, and where it was summarised", () => {
        render(<ContextMeter used={700} estimated={false} window={1000} />)
        expect(
            screen.getByRole("meter", { name: "Context used" }).getAttribute("aria-valuenow"),
        ).toBe("70")

        render(
            <QueryClientProvider client={new QueryClient()}>
                <SummaryMarker text="ATL-3 blocks the release." />
            </QueryClientProvider>,
        )
        expect(screen.getByText(/Summarised here/)).toBeTruthy()
    })

    it("says what each answer used", () => {
        const entry: Entry = {
            at: "2026-12-17T10:00:00Z",
            role: "assistant",
            id: 7,
            parts: [{ text: "Done." }],
            used: { model: "claude-opus-5-5", tokens: 1200, cost: 0.006, durationMs: 4100 },
        }
        render(
            <QueryClientProvider client={new QueryClient()}>
                <Answer entry={entry} workspace="w" chat="c1" />
            </QueryClientProvider>,
        )
        expect(screen.getByText(/claude-opus-5-5 · 1.2K tokens · \$0.0060 · 4.1 s/)).toBeTruthy()
    })
})
