import { screen, waitFor, within } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"
import { settingsApi } from "../../../../shared/api/hooks/settings"
import { discussionsApi } from "../../../../shared/api/hooks/subscriptions"
import { setShow, type Question } from "../../../../shared/lib/confirm"
import { Members } from "./Members"
import { detailsOf, memberOf, show } from "./testing"

const members = [
    memberOf(),
    memberOf({ name: "sam.guest", personId: null }),
    memberOf({
        name: "Dev Menon",
        personId: "p3",
        fromProvider: false,
        addedId: 9,
        addedBy: "Ada",
        addedAt: "2026-12-20T10:00:00Z",
    }),
]

let asked: Question[]

beforeEach(() => {
    asked = []
    setShow((question, go) => {
        asked.push(question)
        go()
    })
    vi.spyOn(discussionsApi, "listDiscussionMembers").mockResolvedValue({
        items: members,
        next: "",
    })
    vi.spyOn(settingsApi, "listPeople").mockResolvedValue({
        items: [
            { id: "p2", name: "Asha Rao" },
            { id: "p4", name: "Meera Nair" },
        ],
        next: "",
    } as never)
})
afterEach(() => {
    setShow(undefined)
    vi.restoreAllMocks()
})

describe("The members of a channel", () => {
    it("says how each came to read it, and lets a member only read the list", async () => {
        show(
            <Members
                channel={detailsOf({ membersStale: true })}
                manages={false}
                close={() => {}}
            />,
        )
        const rows = within(
            await screen.findByRole("list", { hidden: true, name: "Members" }),
        ).getAllByRole("listitem", { hidden: true })
        expect(rows.map((row) => row.querySelector("strong")?.textContent)).toEqual([
            "Asha Rao",
            "sam.guestno kam account",
            "Dev Menon",
        ])
        expect(rows.map((row) => row.querySelector("small")?.textContent)).toEqual([
            "From Slack",
            "From Slack",
            expect.stringMatching(/^Added in kam by Ada, /),
        ])
        expect(screen.getByText(/has not confirmed its member list for a day/)).toBeTruthy()
        expect(screen.queryByRole("button", { hidden: true, name: /^Remove/ })).toBeNull()
        expect(screen.queryByText("Add a person")).toBeNull()
    })

    it("removes someone added here, after asking", async () => {
        const remove = vi.spyOn(discussionsApi, "removeDiscussionMember").mockResolvedValue()
        show(<Members channel={detailsOf()} manages close={() => {}} />)
        await userEvent.click(
            await screen.findByRole("button", { hidden: true, name: "Remove Dev Menon" }),
        )
        expect(asked[0].title).toBe("Remove Dev Menon from planning?")
        await waitFor(() => expect(remove).toHaveBeenCalledWith({ channel: "c1", member: "9" }))
        // Someone who is in the channel at the chat service leaves it there.
        expect(screen.queryByRole("button", { hidden: true, name: "Remove Asha Rao" })).toBeNull()
    })

    it("adds a person of kam who is not in the channel, and says what they will read", async () => {
        const add = vi.spyOn(discussionsApi, "addDiscussionMember").mockResolvedValue()
        show(<Members channel={detailsOf()} manages close={() => {}} />)
        await userEvent.click(
            await screen.findByRole("button", { hidden: true, name: /Add a person/ }),
        )
        // Who reads the channel already is not offered.
        expect(screen.queryByRole("option", { hidden: true, name: /Asha Rao/ })).toBeNull()
        await userEvent.click(await screen.findByText("Meera Nair"))
        expect(
            screen.getByText(/Meera Nair is not in this channel in Slack/).textContent,
        ).toContain("Nobody in Slack is told.")
        await userEvent.click(screen.getByRole("button", { hidden: true, name: "Add" }))
        await waitFor(() =>
            expect(add).toHaveBeenCalledWith({ channel: "c1", body: { personId: "p4" } }),
        )
    })
})
