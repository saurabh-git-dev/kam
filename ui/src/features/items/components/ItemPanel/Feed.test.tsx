import { screen } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { createRef } from "react"
import { describe, expect, it, vi } from "vitest"
import type { Entry } from "./context"
import { Feed } from "./Feed"
import { detailOf, renderPanel } from "./testing"

vi.mock("./DescriptionPost", () => ({
    DescriptionPost: ({ writing }: { writing?: boolean }) => (
        <p>{writing ? "Writing the description" : "The description to edit"}</p>
    ),
    lastEdit: () => undefined,
}))

const described = (description: string, comments = 0) =>
    detailOf({}, { description, counts: { ...detailOf().counts, comments } })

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
    it("shows the title and the tabs above the feed, and changes tab on request", async () => {
        const setTab = vi.fn()
        renderPanel(<Feed feed={createRef()} />, { setTab })
        expect(screen.getByRole("heading", { level: 2 })).toBeTruthy()
        // Activity and Events say how many they hold; the description has no count.
        expect(screen.getAllByRole("tab").map((tab) => tab.textContent)).toEqual([
            "Description",
            "Activity0",
            "Events0",
        ])
        expect(screen.getByRole("tab", { selected: true }).textContent).toBe("Activity0")
        await userEvent.click(screen.getByRole("tab", { name: /^Events/ }))
        expect(setTab).toHaveBeenCalledWith("Events")
    })

    it("shows the description in Activity, to read, until the item has a comment", async () => {
        const editDescription = vi.fn()
        const { unmount } = renderPanel(<Feed feed={createRef()} />, {
            detail: described("Steps to follow"),
            editDescription,
        })
        const card = screen.getByRole("article", { name: "Description" })
        expect(card.textContent).toContain("Steps to follow")
        expect(screen.queryByRole("textbox")).toBeNull()
        // Its Edit goes to the Description tab, in the editor.
        await userEvent.click(screen.getByRole("button", { name: "Edit the description" }))
        expect(editDescription).toHaveBeenCalled()
        unmount()
        renderPanel(<Feed feed={createRef()} />, { detail: described("Steps to follow", 1) })
        expect(screen.queryByRole("article", { name: "Description" })).toBeNull()
    })

    it("offers only a link to write a missing description in Activity, to those who may", async () => {
        const editDescription = vi.fn()
        const { unmount } = renderPanel(<Feed feed={createRef()} />, {
            detail: described(""),
            editDescription,
        })
        await userEvent.click(screen.getByRole("button", { name: "Add a description" }))
        expect(editDescription).toHaveBeenCalled()
        unmount()
        renderPanel(<Feed feed={createRef()} />, { detail: described(""), canEdit: false })
        expect(screen.queryByRole("button", { name: "Add a description" })).toBeNull()
    })

    it("never shows the description under Events", () => {
        renderPanel(<Feed feed={createRef()} />, {
            tab: "Events",
            filter: "Events",
            detail: described("Steps to follow"),
        })
        expect(screen.queryByText("Steps to follow")).toBeNull()
        expect(screen.queryByText(/The description/)).toBeNull()
    })

    it("opens the Description tab in the editor when asked to edit, or when there is none yet", () => {
        const { unmount } = renderPanel(<Feed feed={createRef()} />, {
            tab: "Description",
            writing: 1,
            detail: described("Steps to follow"),
        })
        expect(screen.getByText("Writing the description")).toBeTruthy()
        unmount()
        const again = renderPanel(<Feed feed={createRef()} />, {
            tab: "Description",
            detail: described("Steps to follow"),
        })
        expect(screen.getByText("The description to edit")).toBeTruthy()
        again.unmount()
        renderPanel(<Feed feed={createRef()} />, { tab: "Description", detail: described("") })
        expect(screen.getByText("Writing the description")).toBeTruthy()
    })

    it("counts Activity from the item's answer, before its feed is read", () => {
        const counts = { comments: 2, changes: 3, activities: 9 }
        renderPanel(<Feed feed={createRef()} />, {
            filter: "Activity",
            detail: detailOf({}, { counts: { ...detailOf().counts, ...counts } }),
        })
        expect(screen.getAllByRole("tab").map((tab) => tab.textContent)).toEqual([
            "Description",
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
            "Description",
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
            tab: "Events",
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

    it("puts the events on a timeline, with no faces, faded only in Activity", () => {
        const { unmount } = renderPanel(<Feed feed={createRef()} />, {
            tab: "Events",
            filter: "Events",
            detail: detailOf({ history }),
        })
        const events = screen.getAllByRole("listitem").filter((line) => "event" in line.dataset)
        expect(events).toHaveLength(2)
        expect(events.every((line) => !line.querySelector("[role=img]"))).toBe(true)
        expect(events[0].closest("[data-faded]")).toBeNull()
        unmount()
        renderPanel(<Feed feed={createRef()} />, { tab: "Activity", filter: "Activity" })
        expect(screen.getByRole("tabpanel").hasAttribute("data-faded")).toBe(true)
    })
})
