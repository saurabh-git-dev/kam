import type { ItemSubscription } from "@kam/api"
import { screen, waitFor, within } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"
import { authApi } from "../../../../shared/api/hooks/auth"
import { slackApi } from "../../../../shared/api/hooks/slack"
import { discussionsApi } from "../../../../shared/api/hooks/subscriptions"
import { setShow, type Question } from "../../../../shared/lib/confirm"
import { Subscriptions } from "./Subscriptions"
import { renderPanel } from "./testing"

const place = (change: Partial<ItemSubscription>): ItemSubscription => ({
    id: 1,
    source: "slack",
    channel: "planning",
    member: true,
    thread: false,
    linkId: null,
    channelId: "c1",
    url: "",
    comments: true,
    subscribedBy: "Asha Rao",
    subscribedAt: "2026-12-12T10:00:00Z",
    paused: false,
    stoppedAt: null,
    connected: true,
    ...change,
})

const places = [
    place({}),
    place({ id: 2, thread: true, channel: "support", linkId: 5, comments: false }),
    place({ id: 3, channel: "", member: false, channelId: null, subscribedBy: "Meera Nair" }),
    place({ id: 4, channel: "releases", paused: true, subscribedBy: "Dev Menon" }),
    place({ id: 5, channel: "old-launch", stoppedAt: "2026-12-20T10:00:00Z" }),
]

function answer(items: ItemSubscription[], connected = true) {
    return vi
        .spyOn(discussionsApi, "listItemSubscriptions")
        .mockResolvedValue({ connected, items } as never)
}

let asked: Question[]

beforeEach(() => {
    asked = []
    setShow((question, go) => {
        asked.push(question)
        go()
    })
    vi.spyOn(authApi, "showMe").mockResolvedValue({ id: "p1", permissions: [] } as never)
    vi.spyOn(slackApi, "listItemThreads").mockResolvedValue({ items: [] } as never)
})
afterEach(() => {
    setShow(undefined)
    vi.restoreAllMocks()
})

describe("The subscriptions of an open item", () => {
    it("leads a member to the channel here and to the item's card in the chat service", async () => {
        answer([
            place({ url: "https://app.slack.com/archives/C1/p1" }),
            place({ id: 3, channel: "", member: false, channelId: null }),
        ])
        renderPanel(<Subscriptions />)
        const [mine, other] = within(await screen.findByRole("list")).getAllByRole("listitem")
        expect(within(mine).getByText("# planning").closest("a")?.getAttribute("href")).toBe(
            "/discussions?channel=c1",
        )
        expect(
            within(mine)
                .getByRole("link", { name: "Open the item's card in Slack" })
                .getAttribute("href"),
        ).toBe("https://app.slack.com/archives/C1/p1")
        expect(within(other).queryByRole("link")).toBeNull()
    })

    it("names every kind of place, and hides the channel someone is not in", async () => {
        answer(places)
        renderPanel(<Subscriptions />)
        const rows = within(await screen.findByRole("list")).getAllByRole("listitem")
        expect(rows.map((row) => row.querySelector("strong")?.textContent)).toEqual([
            "# planning",
            "A thread in # support",
            "A channel you are not in",
            "# releasesPaused",
            "# old-launchStopped",
        ])
        expect(screen.getByText(/Changes of ATL-7 are posted in 5 places/)).toBeTruthy()
        expect(rows[3].textContent).toContain(
            "Dev Menon turned it on and may no longer edit this item, so nothing is posted.",
        )
        expect(rows[4].textContent).toContain("Slack can no longer post there.")
        expect(screen.getByText(/Everyone in these channels sees ATL-7's key/)).toBeTruthy()
        // A place where nothing is posted has no comments switch.
        expect(screen.getAllByRole("switch")).toHaveLength(3)
    })

    it("turns the comments of a place off without removing it", async () => {
        const list = answer([place({})])
        const set = vi
            .spyOn(discussionsApi, "setSubscriptionComments")
            .mockResolvedValue(undefined as never)
        renderPanel(<Subscriptions />)
        await userEvent.click(
            await screen.findByRole("switch", { name: "Post comments in # planning" }),
        )
        expect(set.mock.calls[0][0]).toMatchObject({
            item: "i1",
            subscription: "1",
            body: { comments: false },
        })
        await waitFor(() => expect(list).toHaveBeenCalledTimes(2))
    })

    it("asks before it stops posting, and says what stays", async () => {
        answer([place({})])
        const remove = vi
            .spyOn(discussionsApi, "unsubscribeItem")
            .mockResolvedValue(undefined as never)
        renderPanel(<Subscriptions />)
        await userEvent.click(
            await screen.findByRole("button", { name: "Stop posting in # planning" }),
        )
        expect(asked[0].title).toBe("Stop posting ATL-7 in # planning?")
        expect(asked[0].about).toContain("The item's card stays in the channel")
        expect(remove.mock.calls[0][0]).toMatchObject({ item: "i1", subscription: "1" })
    })

    it("lets someone post as themself when who turned it on may no longer edit", async () => {
        answer([place({ id: 4, paused: true })])
        const take = vi
            .spyOn(discussionsApi, "takeOverSubscription")
            .mockResolvedValue(undefined as never)
        renderPanel(<Subscriptions />)
        await userEvent.click(await screen.findByRole("button", { name: "Post as me instead" }))
        expect(take.mock.calls[0][0]).toMatchObject({ subscription: "4" })
    })

    it("shows the places as words to someone who may not edit the item", async () => {
        answer([place({}), place({ id: 4, paused: true, comments: false })])
        renderPanel(<Subscriptions />, { canEdit: false })
        const rows = within(await screen.findByRole("list")).getAllByRole("listitem")
        expect(rows[0].textContent).toContain("· comments too")
        expect(rows[1].textContent).toContain("· no comments")
        expect(screen.queryByRole("switch")).toBeNull()
        expect(screen.queryByRole("button")).toBeNull()
    })

    it("says that nothing is posted yet, and offers to add a place", async () => {
        answer([])
        renderPanel(<Subscriptions />)
        expect(await screen.findByText("This item's changes are not posted anywhere.")).toBeTruthy()
        expect(screen.getByRole("button", { name: "Add a place" })).toBeTruthy()
        expect(screen.queryByRole("list")).toBeNull()
    })

    it("offers no place while no chat service is connected, and keeps the earlier ones listed", async () => {
        answer([place({ connected: false })], false)
        renderPanel(<Subscriptions />)
        expect(await screen.findByText(/No chat service is connected/)).toBeTruthy()
        expect(screen.getByText("Slack is disconnected. Nothing is posted.")).toBeTruthy()
        expect(screen.queryByRole("button", { name: "Add a place" })).toBeNull()
        // Only who may set up integrations is sent there.
        expect(screen.queryByRole("link", { name: "Set up Slack" })).toBeNull()
    })

    it("sends who may set up integrations to the chat service's page", async () => {
        vi.spyOn(authApi, "showMe").mockResolvedValue({
            id: "p1",
            permissions: ["integrations.manage"],
        } as never)
        answer([], false)
        renderPanel(<Subscriptions />)
        const link = await screen.findByRole("link", { name: "Set up Slack" })
        expect(link.getAttribute("href")).toBe("/settings/integrations/slack")
    })

    it("shows why the places could not be read, with a way to try again", async () => {
        vi.spyOn(discussionsApi, "listItemSubscriptions").mockRejectedValue(new Error("No answer"))
        renderPanel(<Subscriptions />)
        expect((await screen.findByRole("alert")).textContent).toBe("No answer")
        expect(screen.getByRole("button", { name: "Try again" })).toBeTruthy()
    })
})
