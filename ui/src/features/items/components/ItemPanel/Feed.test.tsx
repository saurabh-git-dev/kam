import { screen } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { createRef } from "react"
import { describe, expect, it, vi } from "vitest"
import type { Entry } from "./context"
import { Feed } from "./Feed"
import { historyFor, renderPanel } from "./testing"

const reaction = (id: number, emoji: { from?: string; to?: string }) =>
    ({
        id,
        field: "reaction",
        via: "",
        at: "2026-12-30T09:00:00Z",
        name: "Ben",
        actorId: "b1",
        commentId: 5,
        commentGone: false,
        commentAuthor: "Ann",
        oldValue: emoji.from ?? "",
        newValue: emoji.to ?? "",
    }) as Entry

describe("Reactions in an item's history", () => {
    it("are hidden until the person shows them", async () => {
        const showReactions = vi.fn()
        renderPanel(<Feed feed={createRef()} />, {
            current: "Activities",
            history: { ...historyFor({}, "Activities"), showReactions },
        })
        const toggle = screen.getByRole("checkbox", { name: "Show reactions" })
        expect((toggle as HTMLInputElement).checked).toBe(false)
        await userEvent.click(toggle)
        expect(showReactions).toHaveBeenCalledWith(true)
    })

    it("say whose comment it was, and open the comment", () => {
        renderPanel(<Feed feed={createRef()} />, {
            current: "Activities",
            history: {
                ...historyFor({}, "Activities"),
                reactionsShown: true,
                timeline: [reaction(9, { from: "👍" }), reaction(8, { to: "👍" })],
            },
        })
        const lines = screen.getAllByRole("listitem").map((line) => line.textContent ?? "")
        expect(lines[0]).toContain("Ben removed reaction 👍 from Ann's comment")
        expect(lines[1]).toContain("Ben reacted 👍 to Ann's comment")
        expect(screen.getAllByRole("button", { name: "comment" })).toHaveLength(2)
    })
})
