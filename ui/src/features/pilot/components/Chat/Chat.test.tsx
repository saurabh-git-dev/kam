import type { Entry } from "@kam/api"
import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { act, render, screen } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { describe, expect, it, vi } from "vitest"
import { placeOf, type PilotChat } from "../../hooks/usePilotChat"
import { ChatStart } from "./ChatStart"
import { Answer, Question, Thinking } from "./Message"
import { Scope } from "./Scope"
import { Thread } from "./Thread"

describe("Pilot's chat screen", () => {
    it("reads the chat, or what a new one is about, from the address", () => {
        expect(placeOf("?chat=c1")).toMatchObject({ id: "c1", opened: "c1" })
        expect(placeOf("?item=atl-7&research=plan")).toMatchObject({
            id: undefined,
            about: "ATL-7",
            project: "ATL",
            research: "plan",
            opened: "?item=atl-7&research=plan",
        })
        expect(placeOf("?item=atl-7&research=other").research).toBe("")
        expect(placeOf("?research=plan").research).toBe("")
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
        expect(screen.getByText(/AI is turned off/)).toBeTruthy()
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
        const entry = (ending: Entry["ending"], text: string): Entry => ({
            at: "2026-12-17T10:00:00Z",
            role: "assistant",
            ending,
            parts: text ? [{ text }] : [],
        })
        const thread = (...entries: Entry[]) => {
            const chat = {
                workspace: "w",
                place: { id: "c1" },
                chat: { data: {} },
                entries,
                visible: entries,
                send: { mutate, isPending: false },
            }
            return (
                <QueryClientProvider client={new QueryClient()}>
                    <Thread chat={chat as unknown as PilotChat} ask={vi.fn()} />
                </QueryClientProvider>
            )
        }
        const { rerender } = render(thread(entry("cut_off", "Old"), entry("cut_off", "One, two")))
        expect(
            screen.getByText(/reached its length limit/, { selector: "p:has(button)" }),
        ).toBeTruthy()
        expect(screen.getAllByRole("button", { name: "Try again" })).toHaveLength(1)
        await userEvent.click(screen.getByRole("button", { name: "Continue" }))
        expect(mutate).toHaveBeenCalledWith({ continue: true })
        for (const last of [entry("stopped", "One"), entry("cut_off", "")]) {
            rerender(thread(last))
            expect(screen.queryByRole("button", { name: "Continue" })).toBeNull()
            expect(screen.getByRole("button", { name: "Try again" })).toBeTruthy()
        }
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
