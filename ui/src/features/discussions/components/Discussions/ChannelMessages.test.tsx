import type { Message } from "@kam/api"
import { act, screen, waitFor, within } from "@testing-library/react"
import { afterEach, describe, expect, it, vi } from "vitest"
import { ChannelMessages } from "./ChannelMessages"
import { continues, runsOf, textAndFiles } from "./messageRuns"
import { answers, detailsOf, messageOf, show } from "./testing"

const item = {
    projectKey: "ATL",
    number: 7,
    title: "Fix login",
    state: "Review",
    stateGroup: "started",
    stateIcon: "progress",
}
const own: Message["author"] = { name: "kam", kind: "self", personId: null }
const at = (minutes: number) => new Date(Date.UTC(2026, 11, 20, 10, minutes)).toISOString()
const entry = (key: string, text: string, minutes: number, about: Message["item"] = item) =>
    messageOf(key, text, { aboutItem: true, item: about, author: own, sentAt: at(minutes) })
const single = (message: Message) => ({ key: message.key, folded: 0, messages: [message] })

afterEach(() => vi.unstubAllGlobals())

describe("How messages are put together", () => {
    it("lets a message go on from the one above by the same author within five minutes", () => {
        const first = messageOf("1", "one", { sentAt: at(0) })
        expect(continues(first, messageOf("2", "two", { sentAt: at(4) }))).toBe(true)
        expect(continues(first, messageOf("2", "two", { sentAt: at(5) }))).toBe(false)
        expect(continues(undefined, first)).toBe(false)
        const other = { name: "Sam", kind: "person" as const, personId: null }
        expect(continues(first, messageOf("2", "two", { sentAt: at(1), author: other }))).toBe(
            false,
        )
        expect(continues(entry("1", "a", 0), entry("2", "b", 1))).toBe(false)
    })

    it("makes one card of the entries about the same work item that follow each other", () => {
        const other = { ...item, number: 8 }
        const runs = runsOf([
            messageOf("1", "hello", { sentAt: at(0) }),
            entry("2", "ATL-7 · Fix login\nA set status Todo", 1),
            entry("3", "ATL-7 · Fix login\nA set status Done", 2),
            entry("4", "ATL-8 · Other\nA set status Done", 3, other),
            messageOf("5", "bye", { sentAt: at(4) }),
        ])
        expect(runs.map((run) => (run.kind === "item" ? run.entries.length : run.kind))).toEqual([
            "message",
            2,
            1,
            "message",
        ])
    })

    it("tells the line that names a message's files from its text", () => {
        expect(textAndFiles("see this\n\nFiles: a.png, b.pdf")).toEqual([
            "see this",
            "Files: a.png, b.pdf",
        ])
        expect(textAndFiles("older\nFile: a.png")).toEqual(["older", "File: a.png"])
        expect(textAndFiles("File: a.png")).toEqual(["", "File: a.png"])
        expect(textAndFiles("Files: none here\nmore")).toEqual(["Files: none here\nmore", ""])
    })
})

describe("A channel's messages", () => {
    it("shows one face and name for messages that follow each other, and formats their text", async () => {
        answers({
            threads: [
                single(messageOf("1", "**Deploy** steps", { sentAt: at(0) })),
                single(messageOf("2", "ask @Alex Rivera\n\nFile: plan.pdf", { sentAt: at(1) })),
                single(messageOf("3", "later", { sentAt: at(30) })),
            ],
        })
        show(<ChannelMessages channel={detailsOf()} />)
        expect((await screen.findByText("Deploy")).tagName).toBe("STRONG")
        expect(screen.getAllByText("Asha Rao")).toHaveLength(2)
        expect(screen.getByText("@Alex Rivera").className).toContain("text-primary-text")
        expect(screen.getByText("File: plan.pdf").closest(".text-ink-faint")).toBeTruthy()
        // The time of a message that goes on is there for who points at it.
        expect(screen.getAllByRole("time")).toHaveLength(3)
    })

    it("shows kam's posts about a work item as one card, with the item once", async () => {
        answers({
            threads: [
                {
                    key: "1",
                    folded: 0,
                    messages: [
                        entry("1", "ATL-7 · Fix login\nReview", 0),
                        entry("2", "Local Admin set status Todo", 1),
                        messageOf("3", "Thanks", { sentAt: at(2) }),
                        entry("4", "Local Admin commented: **hi**", 3),
                    ],
                },
                {
                    key: "5",
                    folded: 0,
                    messages: [
                        messageOf("5", "A linked thread", { sentAt: at(10) }),
                        entry("6", "ATL-7 · Fix login\nLocal Admin set status Done", 11),
                        messageOf("7", "Deployed", {
                            sentAt: at(12),
                            author: { name: "Deploy Bot", kind: "app", personId: null },
                        }),
                    ],
                },
                single(entry("8", "ATL-9 · Hidden\nTodo", 20, null)),
            ],
        })
        show(<ChannelMessages channel={detailsOf()} />)
        const [card, inThread] = await screen.findAllByRole("link", { name: /Fix login/ })
        expect(card.getAttribute("href")).toBe("/projects/ATL?item=ATL-7")
        expect(screen.getAllByText("Fix login")).toHaveLength(2)
        const changes = within(card.closest(".border-primary") as HTMLElement)
        expect(changes.getByText("Local Admin set status Todo")).toBeTruthy()
        expect(changes.getByText("hi").tagName).toBe("STRONG")
        expect(changes.queryByText("Thanks")).toBeNull()
        expect(changes.queryByText(/ATL-7 · Fix login/)).toBeNull()
        expect(screen.getByText("Thanks")).toBeTruthy()
        // A post in a thread of people names the item once, above its change.
        const posted = within(inThread.closest(".border-primary") as HTMLElement)
        expect(posted.getByText("Local Admin set status Done")).toBeTruthy()
        expect(posted.queryByText(/ATL-7 · Fix login/)).toBeNull()
        // kam's own posts carry its mark; another app keeps its tag.
        expect(screen.getAllByRole("img", { name: "kam" })).toHaveLength(3)
        expect(screen.getByText("Deploy Bot").closest("p")?.textContent).toContain("App")
        // Someone who may not open the item reads what kam posted, with no link.
        expect(screen.getByText("ATL-9 · Hidden").closest("a")).toBeNull()
    })

    it("reads the page before when the reader scrolls up to the earliest message", async () => {
        const watched: { seen: IntersectionObserverCallback }[] = []
        vi.stubGlobal(
            "IntersectionObserver",
            class {
                constructor(seen: IntersectionObserverCallback) {
                    watched.push({ seen })
                }
                observe() {}
                disconnect() {}
            },
        )
        const read = answers()
        read.mockImplementation(async ({ cursor }) =>
            cursor
                ? { items: [single(messageOf("0.1", "Earlier"))], next: "" }
                : { items: [single(messageOf("1.1", "Later"))], next: "n1" },
        )
        show(<ChannelMessages channel={detailsOf()} />)
        await screen.findByText("Later")
        expect(read).toHaveBeenCalledTimes(1)
        await waitFor(() => expect(watched.length).toBeGreaterThan(0))
        await act(async () =>
            watched
                .at(-1)!
                .seen(
                    [{ isIntersecting: true } as IntersectionObserverEntry],
                    {} as IntersectionObserver,
                ),
        )
        expect(await screen.findByText("Earlier")).toBeTruthy()
        expect(screen.queryByRole("button", { name: "Show earlier messages" })).toBeNull()
    })
})
