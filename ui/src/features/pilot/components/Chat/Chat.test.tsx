import type { Entry } from "@kam/api"
import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { act, render, renderHook, screen, waitFor } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { describe, expect, it, vi } from "vitest"
import { ask as askPilot, useAnswer } from "../../pilotAnswer"
import { placeOf, type PilotChat } from "../../hooks/usePilotChat"
import { ChatStart } from "./ChatStart"
import { Answer, Question } from "./Message"
import { Scope } from "./Scope"
import { Thinking } from "./Thoughts"
import { Thread } from "./Thread"

const ended = (ending: Entry["ending"], text: string): Entry => ({
    at: "2026-12-17T10:00:00Z",
    role: "assistant",
    ending,
    parts: text ? [{ text }] : [],
})
const step = (id: string) => ({ step: { id, text: "Read " + id } })

const live = (answer: object) => (
    <QueryClientProvider client={new QueryClient()}>
        <Thread
            chat={
                {
                    workspace: "w",
                    place: { id: "c1" },
                    chat: { data: {} },
                    entries: [],
                    visible: [],
                    waiting: [],
                    send: { isPending: false },
                    answer,
                } as unknown as PilotChat
            }
            ask={vi.fn()}
        />
    </QueryClientProvider>
)

/** An answer whose question Pilot offered choices for. */
const offered = (text: string): Entry => ({
    at: "2026-12-17T10:00:00Z",
    role: "assistant",
    parts: [
        {
            step: {
                id: "t1",
                text: "Offered a choice",
                choices: ["Send it by Slack", "Only the inbox"],
            },
        },
        { text },
    ],
})

describe("Pilot's chat screen", () => {
    it("reads the chat, or what a new one is about, from the address", () => {
        expect(placeOf("?chat=c1")).toMatchObject({ id: "c1", opened: "c1" })
        expect(placeOf("?item=atl-7&start=plan")).toMatchObject({
            id: undefined,
            about: "ATL-7",
            project: "ATL",
            start: "plan",
            opened: "?item=atl-7&start=plan",
        })
        expect(placeOf("?item=atl-7&start=other").start).toBe("")
        expect(placeOf("?start=plan").start).toBe("")
    })

    it("starts a new chat with a ready-made question about the item", async () => {
        const ask = vi.fn()
        render(<ChatStart item="ATL-7" enabled busy={false} ask={ask} />)
        expect(screen.getByRole("heading", { name: "Ask about ATL-7" })).toBeTruthy()
        await userEvent.click(screen.getByRole("button", { name: "What is blocking this?" }))
        expect(ask).toHaveBeenCalledWith("What is blocking this?")
    })

    it("says where to turn AI on when it is off, and offers no questions", () => {
        render(<ChatStart enabled={false} busy={false} ask={vi.fn()} />)
        expect(screen.getByText(/Pilot is turned off/)).toBeTruthy()
        expect(screen.getByRole("link", { name: "Settings" })).toBeTruthy()
        expect(screen.queryByRole("button")).toBeNull()
    })

    it("shows the question and an answer that ended early with Try again", () => {
        const entry: Entry = {
            at: "2026-12-17T10:00:00Z",
            role: "assistant",
            ending: "stopped",
            parts: [{ text: "The release waits on ATL-3." }],
        }
        render(
            <QueryClientProvider client={new QueryClient()}>
                <Question text="What blocks the release?" />
                <Answer
                    entry={entry}
                    workspace="w"
                    chat="c1"
                    retry={<button type="button">Try again</button>}
                />
            </QueryClientProvider>,
        )
        expect(screen.getByText("What blocks the release?")).toBeTruthy()
        const answer = screen.getByRole("article", { name: "Answer from Pilot" })
        expect(answer.textContent).toContain("The release waits on ATL-3.")
        expect(screen.getByRole("button", { name: "Try again" })).toBeTruthy()
        expect(screen.getByRole("button", { name: "Copy answer" })).toBeTruthy()
    })

    it("offers to continue only the last answer, and only when it was cut off", async () => {
        const mutate = vi.fn()
        const thread = (...entries: Entry[]) => {
            const chat = {
                workspace: "w",
                place: { id: "c1" },
                chat: { data: {} },
                entries,
                visible: entries,
                waiting: [],
                send: { mutate, isPending: false },
            }
            return (
                <QueryClientProvider client={new QueryClient()}>
                    <Thread chat={chat as unknown as PilotChat} ask={vi.fn()} />
                </QueryClientProvider>
            )
        }
        const { rerender } = render(thread(ended("cut_off", "Old"), ended("cut_off", "One, two")))
        expect(
            screen.getByText(/reached its length limit/, { selector: "p:has(button)" }),
        ).toBeTruthy()
        expect(screen.getAllByRole("button", { name: "Try again" })).toHaveLength(1)
        await userEvent.click(screen.getByRole("button", { name: "Continue" }))
        expect(mutate).toHaveBeenCalledWith({ continue: true })
        for (const last of [ended("stopped", "One"), ended("cut_off", "")]) {
            rerender(thread(last))
            expect(screen.queryByRole("button", { name: "Continue" })).toBeNull()
            expect(screen.getByRole("button", { name: "Try again" })).toBeTruthy()
        }
        rerender(thread(ended("empty", "")))
        expect(screen.getByText(/ended without an answer/)).toBeTruthy()
    })

    it("offers Pilot's choices under its latest answer only, and sends one as the reply", async () => {
        const ask = vi.fn()
        const entries = [offered("Email isn't set up. Send it by Slack?"), offered("Which one?")]
        const chat = {
            workspace: "w",
            place: { id: "c1" },
            chat: { data: {} },
            entries,
            visible: entries,
            waiting: [],
            send: { isPending: false },
        }
        render(
            <QueryClientProvider client={new QueryClient()}>
                <Thread chat={chat as unknown as PilotChat} ask={ask} />
            </QueryClientProvider>,
        )
        expect(screen.getAllByRole("button", { name: "Send it by Slack" })).toHaveLength(1)
        expect(screen.queryByText("Offered a choice")).toBeNull()
        await userEvent.click(screen.getByRole("button", { name: "Send it by Slack" }))
        expect(ask).toHaveBeenCalledWith("Send it by Slack")
    })

    it("says that Pilot is thinking and for how long", () => {
        vi.useFakeTimers()
        try {
            render(<Thinking since={Date.now() - 4000} />)
            expect(screen.getByRole("status").textContent).toBe("Thinking…")
            expect(screen.getByText("4 s")).toBeTruthy()
            act(() => vi.advanceTimersByTime(3000))
            expect(screen.getByText("7 s")).toBeTruthy()
        } finally {
            vi.useRealTimers()
        }
    })

    it("shows the newest line of its thinking, and folds it once the text starts", async () => {
        const thought = "**Plan**\nCompare [both](https://evil.example) items"
        const { container, rerender } = render(
            live({ parts: [{ thought }], thinkingSince: Date.now() }),
        )
        expect(screen.getByText("Compare [both](https://evil.example) items")).toBeTruthy()
        expect(screen.queryByText(/Plan/)).toBeNull()
        expect(screen.queryByRole("button")).toBeNull()

        rerender(live({ parts: [{ thought, took: 11_800 }, { text: "Two items." }] }))
        expect(screen.getByText(/^Compare/)).toBeTruthy()
        expect(screen.queryByText(/Plan/)).toBeNull()
        await userEvent.click(screen.getByRole("button", { name: "Thought for 12 s" }))
        expect(screen.getByText(/Compare/).textContent).toMatch(/^Plan\s+Compare/)
        expect(container.querySelector("a, img")).toBeNull()
    })

    it("counts on when it thinks again after a lookup, and shows no zero", () => {
        const lookup = { step: { id: "a", text: "Read a" } }
        const { rerender } = render(
            live({
                parts: [{ thought: "First", took: 1600 }, lookup],
                thinkingSince: Date.now() - 1500,
            }),
        )
        expect(screen.getByText("3 s")).toBeTruthy()
        expect(screen.getByText("First")).toBeTruthy()
        rerender(live({ parts: [{ thought: "First", took: 300 }, { text: "Done." }] }))
        expect(screen.getByRole("button", { name: "Thought for 1 s" })).toBeTruthy()
    })

    it("folds a saved summary, and thinking between lookups into one", async () => {
        render(
            <QueryClientProvider client={new QueryClient()}>
                <Answer
                    entry={{
                        ...ended(undefined, ""),
                        parts: [
                            { thought: "First" },
                            step("a"),
                            { thought: "Then" },
                            step("b"),
                        ] as Entry["parts"],
                    }}
                    workspace="w"
                    chat="c1"
                />
            </QueryClientProvider>,
        )
        await userEvent.click(screen.getByRole("button", { name: "Thoughts" }))
        expect(screen.getByText(/First\s+Then/)).toBeTruthy()
        expect(screen.getAllByRole("listitem")).toHaveLength(2)
    })

    it("collects a thought while the answer is read, apart from its text", async () => {
        let send!: ReadableStreamDefaultController<Uint8Array>
        const body = new ReadableStream<Uint8Array>({ start: (control) => void (send = control) })
        vi.stubGlobal(
            "fetch",
            vi.fn(async () => new Response(body)),
        )
        const line = (value: object) =>
            send.enqueue(new TextEncoder().encode(JSON.stringify(value) + "\n"))
        try {
            const { result } = renderHook(() => useAnswer("c9"))
            await act(() => askPilot("/x", "c9", { text: "Why?" }, 0, async () => {}))
            line({ thinking: true })
            line({ thought: "One, " })
            line({ thought: "two" })
            await waitFor(() => expect(result.current?.parts).toEqual([{ thought: "One, two" }]))
            expect(result.current?.thinkingSince).toBeTruthy()
            line({ thinking: false })
            line({ text: "Because." })
            await waitFor(() =>
                expect(result.current?.parts).toEqual([
                    { thought: "One, two", took: expect.any(Number) },
                    { text: "Because." },
                ]),
            )
            line({ end: true, ending: "", message: "" })
            await waitFor(() => expect(result.current).toBeUndefined())
        } finally {
            vi.unstubAllGlobals()
        }
    })

    it("names the projects a chat may use on its button", () => {
        const projects = [
            { key: "ATL", name: "kam" },
            { key: "WEB", name: "Website" },
        ]
        const { rerender } = render(
            <Scope
                value={null}
                projects={projects}
                readOnly={false}
                setReadOnly={vi.fn()}
                change={vi.fn()}
            />,
        )
        expect(
            screen.getByRole("button", { name: "Projects Pilot may use: all" }).textContent,
        ).toBe("All projects")
        rerender(
            <Scope
                value={["ATL", "WEB"]}
                projects={projects}
                readOnly
                setReadOnly={vi.fn()}
                change={vi.fn()}
            />,
        )
        expect(
            screen.getByRole("button", { name: "Projects Pilot may use: kam, Website" })
                .textContent,
        ).toBe("2 projects · read only")
    })
})
