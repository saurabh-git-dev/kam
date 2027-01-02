import { screen } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { createRef } from "react"
import { describe, expect, it, vi } from "vitest"
import type { Entry } from "./context"
import { Feed } from "./Feed"
import { detailOf, renderPanel } from "./testing"

vi.mock("./DescriptionPost", () => ({ DescriptionPost: () => <p>The description</p> }))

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
    it("shows the description first, then the filters, and changes filter on request", async () => {
        const setFilter = vi.fn()
        renderPanel(<Feed feed={createRef()} />, { filter: "Activity", setFilter })
        const [description, tabs] = [
            screen.getByText("The description"),
            screen.getByRole("tablist"),
        ]
        expect(
            description.compareDocumentPosition(tabs) & Node.DOCUMENT_POSITION_FOLLOWING,
        ).toBeTruthy()
        expect(screen.getAllByRole("tab").map((tab) => tab.textContent)).toEqual([
            "Activity",
            "Comments",
            "Code",
            "Slack",
            "All",
        ])
        await userEvent.click(screen.getByRole("tab", { name: "All" }))
        expect(setFilter).toHaveBeenCalledWith("All")
    })

    it("shows reactions only under All, oldest first, and opens the comment", () => {
        const { unmount } = renderPanel(<Feed feed={createRef()} />, {
            filter: "Activity",
            detail: detailOf({ history }),
        })
        expect(screen.queryByText(/reacted/)).toBeNull()
        unmount()
        renderPanel(<Feed feed={createRef()} />, { filter: "All", detail: detailOf({ history }) })
        const lines = screen
            .getAllByRole("listitem")
            .filter((line) => line.dataset.dayLine === undefined)
            .map((line) => line.textContent ?? "")
        expect(lines[0]).toContain("Ben reacted 👍 to someone's comment")
        expect(lines[1]).toContain("Ben removed reaction 👍 from someone's comment")
        expect(screen.getAllByRole("button", { name: "comment" })).toHaveLength(2)
    })
})
