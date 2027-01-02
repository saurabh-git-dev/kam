import { screen, waitFor } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"
import { authApi } from "../../../../shared/api/hooks/auth"
import { itemsApi } from "../../../../shared/api/hooks/items"
import type { Entry } from "./context"
import { ReactButton, Reactions } from "./Reactions"
import { detailOf, renderPanel } from "./testing"

const comment = { id: 5, field: "comment", name: "Ada", actorId: "p1", newValue: "Hi" } as Entry
const reactions = [
    { commentId: 5, emoji: "👍", personId: "p2", name: "Grace", mine: false },
    { commentId: 5, emoji: "👍", personId: "p1", name: "Ada", mine: true },
    { commentId: 5, emoji: "🎉", personId: "p2", name: "Grace", mine: false },
    { commentId: 6, emoji: "👀", personId: "p2", name: "Grace", mine: false },
]

// The reader is Ada, whose own reactions read as You.
beforeEach(() => vi.spyOn(authApi, "showMe").mockResolvedValue({ id: "p1" } as never))
afterEach(() => vi.restoreAllMocks())

describe("Reactions under a comment", () => {
    it("shows a chip per emoji with its count, marks the reader's own, and toggles it", async () => {
        const react = vi.spyOn(itemsApi, "react").mockResolvedValue()
        renderPanel(<Reactions entry={comment} />, {
            detail: detailOf({ reactions, history: [comment] }),
        })
        const thumbs = await screen.findByRole("button", { name: /Grace and You reacted with 👍/ })
        expect(thumbs.textContent).toBe("👍2")
        expect(thumbs.getAttribute("aria-pressed")).toBe("true")
        const party = screen.getByRole("button", { name: "Grace reacted with 🎉" })
        expect(party.getAttribute("aria-pressed")).toBe("false")
        expect(screen.queryByText("👀")).toBeNull()

        await userEvent.click(thumbs)
        await userEvent.click(party)
        await waitFor(() => expect(react).toHaveBeenCalledTimes(2))
        expect(react.mock.calls.map(([one]) => [one.comment, one.body])).toEqual([
            ["5", { emoji: "👍", added: false }],
            ["5", { emoji: "🎉", added: true }],
        ])
    })

    it("shows no row under a comment without reactions; its header reacts", () => {
        renderPanel(
            <>
                <Reactions entry={{ ...comment, id: 9 }} />
                <ReactButton entry={{ ...comment, id: 9 }} />
            </>,
            { detail: detailOf({ reactions, history: [comment] }) },
        )
        expect(screen.queryByRole("group", { name: "Reactions" })).toBeNull()
        expect(screen.getByRole("button", { name: "React to Ada" })).toBeTruthy()
    })
})

describe("The reaction picker", () => {
    it("offers the quick reactions, and More finds any emoji by name", async () => {
        const react = vi.spyOn(itemsApi, "react").mockResolvedValue()
        renderPanel(<Reactions entry={comment} />, {
            detail: detailOf({ reactions, history: [comment] }),
        })
        await userEvent.click(screen.getByRole("button", { name: "React to the comment by Ada" }))
        for (const emoji of ["👍", "👎", "😄", "🎉", "😕", "❤️", "🚀", "👀"])
            expect(
                screen.getByRole("button", {
                    name: new RegExp("React with " + emoji),
                    hidden: true,
                }),
            ).toBeTruthy()
        await userEvent.click(screen.getByRole("button", { name: "More", hidden: true }))
        await userEvent.type(
            screen.getByRole("searchbox", { name: "Search emoji", hidden: true }),
            "unicorn",
        )
        await userEvent.click(screen.getByRole("button", { name: /React with 🦄/, hidden: true }))
        await waitFor(() => expect(react).toHaveBeenCalledTimes(1))
        expect(react.mock.calls[0][0].body).toEqual({ emoji: "🦄", added: true })
    })

    it("takes the reader's own reaction off when they pick it again", async () => {
        const react = vi.spyOn(itemsApi, "react").mockResolvedValue()
        renderPanel(<Reactions entry={comment} />, {
            detail: detailOf({ reactions, history: [comment] }),
        })
        await userEvent.click(screen.getByRole("button", { name: "React to the comment by Ada" }))
        await userEvent.click(screen.getByRole("button", { name: /React with 👍/, hidden: true }))
        await waitFor(() => expect(react).toHaveBeenCalledTimes(1))
        expect(react.mock.calls[0][0].body).toEqual({ emoji: "👍", added: false })
    })
})
