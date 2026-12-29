import { render, screen } from "@testing-library/react"
import { describe, expect, it } from "vitest"
import type { PilotChat } from "../../hooks/usePilotChat"
import { Elsewhere, SessionStrip } from "./SessionStrip"

const about = {
    kind: "session",
    state: "done",
    model: "Sonnet",
    role: "main",
    startedAt: "2026-12-29T10:00:00Z",
    endedAt: "2026-12-29T10:00:40Z",
    tokens: 0,
    cost: 0,
}
const chat = (data: object, more: object = {}) =>
    ({
        chat: { data: { about, parent: null, elsewhere: false, ...data } },
        subs: { data: [] },
        ...more,
    }) as unknown as PilotChat

describe("how a session stands", () => {
    it("says nothing about a chat that is simply done", () => {
        const { container } = render(<SessionStrip chat={chat({})} />)
        expect(container.textContent).toBe("")
    })

    it("names a bad end, and counts the sub sessions", () => {
        const sub = { ...about, id: "s", kind: "sub", state: "empty" }
        render(
            <SessionStrip
                chat={chat(
                    { about: { ...about, state: "interrupted" } },
                    { subs: { data: [sub] } },
                )}
            />,
        )
        const strip = screen.getByLabelText("How this session stands")
        expect(strip.textContent).toContain("Interrupted by a restart")
        expect(strip.textContent).toContain("1 sub session · 1 ended without an answer")
    })

    it("shows work in this tab before kam was read again", () => {
        render(<SessionStrip chat={chat({}, { answer: {} })} />)
        expect(screen.getByLabelText("How this session stands").textContent).toContain("Working")
    })

    it("sends a session of another place back there", () => {
        const data = {
            elsewhere: true,
            place: "Slack",
            placeName: "a message",
            placeLink: "https://example.test/m",
        }
        render(
            <>
                <SessionStrip chat={chat(data)} />
                <Elsewhere chat={chat(data)} />
            </>,
        )
        expect(screen.getByLabelText("How this session stands").textContent).toContain(
            "Slack · a message",
        )
        expect(screen.getByRole("link", { name: "Continue there" }).getAttribute("href")).toBe(
            "https://example.test/m",
        )
    })
})
