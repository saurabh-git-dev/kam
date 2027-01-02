import type { Available, Entry, ShowSessionAnswer } from "@kam/api"
import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { act, fireEvent, render, renderHook, screen, within } from "@testing-library/react"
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
        const chat = { model: "gpt", effort: "" } as ShowSessionAnswer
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

    it("shows the model and its effort in one button, and the levels of the model pointed at", async () => {
        const picks: unknown[] = []
        const chosen = {
            choice: { model: "opus", effort: "high" },
            model: opus,
            changed: false,
            pick: (next: unknown) => picks.push(next),
        }
        render(
            <QueryClientProvider client={new QueryClient()}>
                <ModelPicker models={[opus, gpt]} chosen={chosen} />
            </QueryClientProvider>,
        )
        const button = screen.getByRole("button", { name: "Model" })
        expect(button.textContent).toContain("Claude Opus")
        expect(button.textContent).toContain("High")
        expect(button.querySelector("svg")).toBeTruthy()

        fireEvent.click(button)
        const levels = await screen.findByRole("group", {
            name: "Effort of Claude Opus",
            hidden: true,
        })
        fireEvent.click(within(levels).getByRole("button", { name: /Low/, hidden: true }))
        expect(picks).toEqual([{ model: "opus", effort: "low" }])

        // A model without levels has no effort side, and leaves the effort empty.
        fireEvent.click(button)
        const other = await screen.findByRole("button", { name: /GPT/, hidden: true })
        fireEvent.mouseEnter(other)
        expect(screen.queryByRole("group", { name: /Effort of/, hidden: true })).toBeNull()
        fireEvent.click(other)
        expect(picks[1]).toEqual({ model: "gpt", effort: "" })
    })

    it("shows how full the chat is, and where it was summarised", () => {
        render(<ContextMeter used={700} estimated={false} window={1000} compactAt={600} />)
        const meter = screen.getByRole("meter", { name: "Context used" })
        expect(meter.getAttribute("aria-valuenow")).toBe("70")
        // It says where the model has the chat summarised, and shows that the chat is past it.
        expect(meter.getAttribute("aria-valuetext")).toContain("Summarised at 600")
        expect(meter.querySelector(".stroke-amber-500")).toBeTruthy()

        render(
            <QueryClientProvider client={new QueryClient()}>
                <SummaryMarker text="ATL-3 blocks the release." />
            </QueryClientProvider>,
        )
        expect(screen.getByText(/Summarised here/)).toBeTruthy()
    })

    it("says what each answer used, and where it was asked", async () => {
        const entry: Entry = {
            at: "2026-12-17T10:00:00Z",
            role: "assistant",
            id: 7,
            parts: [{ text: "Done." }],
            used: { model: "claude-opus-5-5", tokens: 1200, cost: 0.006, durationMs: 4100 },
        }
        render(
            <QueryClientProvider client={new QueryClient()}>
                <Answer entry={entry} workspace="w" chat="c1" place="Slack" />
            </QueryClientProvider>,
        )
        fireEvent.focus(screen.getByRole("button", { name: "About this answer" }))
        expect(await screen.findByText("claude-opus-5-5")).toBeTruthy()
        expect(screen.getByText("1.2K tokens · $0.0060")).toBeTruthy()
        expect(screen.getByText("4.1 s")).toBeTruthy()
        expect(screen.getByText("Slack")).toBeTruthy()
        expect(screen.getByText("Posted there")).toBeTruthy()
    })
})
