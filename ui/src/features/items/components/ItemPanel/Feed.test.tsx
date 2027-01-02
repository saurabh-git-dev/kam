import { screen } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { createRef } from "react"
import { describe, expect, it, vi } from "vitest"
import type { Entry } from "./context"
import { Feed } from "./Feed"
import { detailOf, renderPanel } from "./testing"

vi.mock("./DescriptionPost", () => ({
    DescriptionPost: ({ overlay }: { overlay?: boolean }) => !overlay && <p>The description</p>,
    lastEdit: () => undefined,
}))

const reaction = (id: number, emoji: { from?: string; to?: string }) =>
    ({
        id,
        field: "reaction",
        via: "",
        at: "2026-12-30T09:0" + id + ":00Z",
        name: "Ben",
        actorId: "b1",
        commentId: 5,
        commentGone: false,
        oldValue: emoji.from ?? "",
        newValue: emoji.to ?? "",
    }) as Entry
const history = [reaction(8, { to: "👍" }), reaction(9, { from: "👍" })]

describe("The feed of an item", () => {
    it("shows the title and the filters above the feed, the description as its first card, and changes filter on request", async () => {
        const setFilter = vi.fn()
        renderPanel(<Feed feed={createRef()} />, { filter: "Activity", setFilter })
        const [description, tabs] = [
            screen.getByText("The description"),
            screen.getByRole("tablist"),
        ]
        expect(
            tabs.compareDocumentPosition(description) & Node.DOCUMENT_POSITION_FOLLOWING,
        ).toBeTruthy()
        expect(screen.getByRole("heading", { level: 2 })).toBeTruthy()
        // The description is in sight, so the tabs row does not offer it.
        expect(screen.queryByRole("button", { name: /description/i })).toBeNull()
        // Each says how many it holds.
        expect(screen.getAllByRole("tab").map((tab) => tab.textContent)).toEqual([
            "Activity0",
            "Events0",
        ])
        await userEvent.click(screen.getByRole("tab", { name: /^Events/ }))
        expect(setFilter).toHaveBeenCalledWith("Events")
    })

    it("counts Activity from the item's answer, before its feed is read", () => {
        const counts = { comments: 2, changes: 3, activities: 9 }
        renderPanel(<Feed feed={createRef()} />, {
            filter: "Activity",
            detail: detailOf({}, { counts: { ...detailOf().counts, ...counts } }),
        })
        expect(screen.getAllByRole("tab").map((tab) => tab.textContent)).toEqual([
            "Activity5",
            "Events9",
        ])
    })

    it("shows no Activity count while a part of it is missing", () => {
        const counts = { ...detailOf().counts, comments: undefined as unknown as number }
        renderPanel(<Feed feed={createRef()} />, {
            filter: "Activity",
            detail: detailOf({}, { counts }),
        })
        expect(screen.getAllByRole("tab").map((tab) => tab.textContent)).toEqual([
            "Activity",
            "Events0",
        ])
    })

    it("shows reactions only under Events, oldest first, and opens the comment", () => {
        const { unmount } = renderPanel(<Feed feed={createRef()} />, {
            filter: "Activity",
            detail: detailOf({ history }),
        })
        expect(screen.queryByText(/reacted/)).toBeNull()
        unmount()
        renderPanel(<Feed feed={createRef()} />, {
            filter: "Events",
            detail: detailOf({ history }),
        })
        const lines = screen
            .getAllByRole("listitem")
            .filter((line) => line.dataset.dayLine === undefined)
            .map((line) => line.textContent ?? "")
        expect(lines[0]).toContain("Ben reacted 👍 to someone's comment")
        expect(lines[1]).toContain("Ben removed reaction 👍 from someone's comment")
        expect(screen.getAllByRole("button", { name: "comment" })).toHaveLength(2)
    })
})
