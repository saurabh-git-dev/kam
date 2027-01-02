import type { ItemPlace } from "@kam/api"
import { screen, waitFor, within } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"
import { authApi } from "../../../../shared/api/hooks/auth"
import { discussionsApi } from "../../../../shared/api/hooks/subscriptions"
import { setShow, type Question } from "../../../../shared/lib/confirm"
import { messageOf } from "../../../discussions/components/Discussions/testing"
import { Discussions } from "./Discussions"
import { renderPanel } from "./testing"

const place = (change: Partial<ItemPlace> = {}): ItemPlace => ({
    kind: "channel",
    source: "slack",
    member: true,
    channelId: "c1",
    channelName: "planning",
    channelKey: "C1",
    thread: "",
    url: "",
    archived: false,
    sync: "off",
    connected: true,
    linkId: null,
    linkedBy: "Asha Rao",
    linkedAt: "2026-12-12T10:00:00Z",
    synced: false,
    importing: false,
    messages: 0,
    startedAt: null,
    subscriptionId: 1,
    updates: true,
    comments: true,
    subscribedBy: "Asha Rao",
    paused: false,
    stoppedAt: null,
    ...change,
})

const thread = (change: Partial<ItemPlace> = {}) =>
    place({
        kind: "thread",
        channelName: "support",
        thread: "1.1",
        url: "https://slack.test/t/1",
        linkId: 5,
        sync: "thread",
        synced: true,
        messages: 7,
        startedAt: "2026-12-31T08:00:00Z",
        subscriptionId: null,
        updates: false,
        comments: false,
        subscribedBy: "",
        ...change,
    })

const answer = (places: ItemPlace[], connected = ["slack"]) =>
    vi.spyOn(discussionsApi, "listItemDiscussions").mockResolvedValue({ connected, places })

const row = async (name: string) => (await screen.findByText(name)).closest("li") as HTMLLIElement

let asked: Question[]

beforeEach(() => {
    asked = []
    setShow((question, go) => {
        asked.push(question)
        go()
    })
    vi.spyOn(authApi, "showMe").mockResolvedValue({ id: "p1", permissions: [] } as never)
})
afterEach(() => {
    setShow(undefined)
    vi.restoreAllMocks()
})

describe("The Discussions tab of an open item", () => {
    it("lists each channel and thread once, with what it is and who linked it", async () => {
        answer([place(), thread()])
        renderPanel(<Discussions />)
        const linked = await screen.findByRole("region", { name: "Discussions" })
        expect(within(linked).getAllByRole("listitem")).toHaveLength(2)
        const channel = await row("# planning")
        expect(channel.textContent).not.toContain("Channel")
        expect(channel.textContent).not.toContain("Thread")
        expect(channel.textContent).not.toContain("Linked by")
        await userEvent.hover(within(channel).getByRole("link", { name: "# planning" }))
        expect(
            (await screen.findAllByText("Linked by Asha Rao")).every((e) => !e.closest("li")),
        ).toBe(true)
        expect(within(channel).getByRole("img", { name: "Slack" })).toBeTruthy()
        expect(within(channel).getByRole("link", { name: "# planning" }).getAttribute("href")).toBe(
            "/discussions?channel=c1",
        )
        const inThread = await row("# support")
        expect(inThread.textContent).toMatch(/# support· Thread· 31 Dec/)
        expect(inThread.textContent).not.toContain("Linked by")
        expect(
            within(inThread)
                .getByText(/31 Dec/)
                .getAttribute("datetime"),
        ).toBe("2026-12-31T08:00:00Z")
        expect(inThread.textContent).toContain("Messages synced.")
        // A thread has no switch for keeping its messages: only Updates and Comments too.
        expect(within(inThread).getAllByRole("switch")).toHaveLength(2)
    })

    it("turns a thread's updates on, and its comments only while the updates are on", async () => {
        answer([thread()])
        const subscribe = vi.spyOn(discussionsApi, "subscribeItem").mockResolvedValue()
        renderPanel(<Discussions />)
        const comments = await screen.findByRole("switch", { name: "Post comments in # support" })
        expect((comments as HTMLButtonElement).disabled).toBe(true)
        await userEvent.click(screen.getByRole("switch", { name: "Post updates in # support" }))
        await waitFor(() =>
            expect(subscribe.mock.calls[0][0]).toMatchObject({
                body: { linkId: 5, comments: false },
            }),
        )
    })

    it("changes the comments of a place, and stops its updates after asking", async () => {
        answer([place()])
        const comments = vi.spyOn(discussionsApi, "setSubscriptionComments").mockResolvedValue()
        const stop = vi.spyOn(discussionsApi, "unsubscribeItem").mockResolvedValue()
        renderPanel(<Discussions />)
        await userEvent.click(
            await screen.findByRole("switch", { name: "Post comments in # planning" }),
        )
        await waitFor(() =>
            expect(comments.mock.calls[0][0]).toMatchObject({
                subscription: "1",
                body: { comments: false },
            }),
        )
        await userEvent.click(screen.getByRole("switch", { name: "Post updates in # planning" }))
        expect(asked[0].title).toBe("Stop posting ATL-7 in # planning?")
        await waitFor(() => expect(stop.mock.calls[0][0]).toMatchObject({ subscription: "1" }))
    })

    it("opens the place in its chat service and removes it from the row's menu", async () => {
        answer([thread({ subscriptionId: 2, updates: true }), place()])
        const unlink = vi.spyOn(discussionsApi, "removeItemDiscussionLink").mockResolvedValue()
        const stop = vi.spyOn(discussionsApi, "unsubscribeItem").mockResolvedValue()
        renderPanel(<Discussions />)
        await userEvent.click(await screen.findByRole("button", { name: "More for # support" }))
        expect(
            (
                await screen.findByRole("menuitem", { name: "Open in Slack", hidden: true })
            ).getAttribute("href"),
        ).toBe("https://slack.test/t/1")
        await userEvent.click(screen.getByRole("menuitem", { name: "Remove…", hidden: true }))
        expect(asked[0].title).toBe("Remove a thread in # support from ATL-7?")
        // Removing a thread ends its link, and its updates with it.
        await waitFor(() => expect(unlink.mock.calls[0][0]).toMatchObject({ link: "5" }))
        expect(stop).not.toHaveBeenCalled()
        await userEvent.click(screen.getByRole("button", { name: "More for # planning" }))
        await userEvent.click(
            await screen.findByRole("menuitem", { name: "Remove…", hidden: true }),
        )
        await waitFor(() => expect(stop.mock.calls[0][0]).toMatchObject({ subscription: "1" }))
    })

    it("shows the messages kept of a thread in a dialog when asked, to read only", async () => {
        answer([thread({ messages: 2 })])
        const read = vi.spyOn(discussionsApi, "showDiscussionThread").mockResolvedValue({
            key: "1.1",
            folded: 0,
            messages: [messageOf("1.1", "Login fails on Safari"), messageOf("1.2", "Looking")],
        })
        renderPanel(<Discussions />)
        const show = await screen.findByRole("button", { name: "View 2 messages" })
        expect(read).not.toHaveBeenCalled()
        await userEvent.click(show)
        const dialog = within(await screen.findByRole("dialog", { hidden: true }))
        expect(dialog.getByText("# support")).toBeTruthy()
        expect(await dialog.findByText("Login fails on Safari")).toBeTruthy()
        expect(read).toHaveBeenCalledWith({ channel: "c1", thread: "1.1" }, expect.anything())
        expect(screen.queryByRole("textbox")).toBeNull()
    })

    it("names nothing of a channel the reader is not in, and says why nothing is posted", async () => {
        answer([
            place({ member: false, channelId: null, channelName: "", channelKey: "" }),
            place({ channelName: "releases", subscriptionId: 4, paused: true }),
            place({
                channelName: "old-launch",
                subscriptionId: 5,
                updates: false,
                stoppedAt: "2026-12-20T10:00:00Z",
            }),
        ])
        const takeOver = vi.spyOn(discussionsApi, "takeOverSubscription").mockResolvedValue()
        renderPanel(<Discussions />)
        const hidden = await row("A channel you are not in")
        expect(within(hidden).queryByRole("link")).toBeNull()
        expect((await row("# releases")).textContent).toContain("Paused")
        await userEvent.click(screen.getByRole("button", { name: "Post as me instead" }))
        await waitFor(() => expect(takeOver.mock.calls[0][0]).toMatchObject({ subscription: "4" }))
        const stopped = await row("# old-launch")
        expect(stopped.textContent).toContain("Slack can no longer post there")
        // Updates start again in a channel the reader still sees.
        const again = within(stopped).getByRole("switch", { name: "Post updates in # old-launch" })
        expect((again as HTMLButtonElement).disabled).toBe(false)
    })

    it("says plainly that a channel is archived, leaves its switches on, and restores it", async () => {
        answer([
            place({ archived: true }),
            thread({ archived: true, sync: "off", synced: false }),
            place({
                archived: true,
                channelName: "private",
                channelKey: "",
                subscriptionId: 9,
                stoppedAt: "2026-12-20T10:00:00Z",
            }),
        ])
        const subscribe = vi.spyOn(discussionsApi, "subscribeItem").mockResolvedValue()
        const restore = vi.spyOn(discussionsApi, "restoreItemDiscussion").mockResolvedValue()
        renderPanel(<Discussions />)
        const channel = await row("# planning")
        expect(channel.textContent).toContain(
            "This channel is archived, so updates are not posted. Restore it to post updates again.",
        )
        for (const one of screen.getAllByRole("switch"))
            expect((one as HTMLButtonElement).disabled).toBe(true)
        for (const name of ["Post updates in # planning", "Post comments in # planning"])
            expect(screen.getByRole("switch", { name }).getAttribute("aria-checked")).toBe("true")
        await userEvent.click(within(channel).getByRole("button", { name: "Restore" }))
        await waitFor(() =>
            expect(restore.mock.calls[0][0]).toMatchObject({ body: { subscriptionId: 1 } }),
        )
        const inThread = await row("# support")
        // The line about the archive says it already.
        expect(within(inThread).queryByText("Sync off")).toBeNull()
        await userEvent.click(within(inThread).getByRole("button", { name: "Restore" }))
        await waitFor(() => expect(restore.mock.calls[1][0]).toMatchObject({ body: { linkId: 5 } }))
        expect(subscribe).not.toHaveBeenCalled()
        // Archived is not Stopped, and a channel the reader does not see is not theirs to restore.
        const unseen = await row("# private")
        expect(unseen.textContent).not.toContain("Stopped")
        expect(within(unseen).queryByRole("button", { name: "Restore" })).toBeNull()
    })

    it("offers no Restore to someone who may not edit the item", async () => {
        answer([place({ archived: true })])
        renderPanel(<Discussions />, { canEdit: false })
        expect((await row("# planning")).textContent).toContain("This channel is archived")
        expect(screen.queryByRole("button", { name: "Restore" })).toBeNull()
    })

    it("marks a thread whose channel's sync is off, and says why", async () => {
        answer([thread({ sync: "off", synced: false }), place()])
        renderPanel(<Discussions />)
        const inThread = await row("# support")
        expect(inThread.textContent).not.toContain("Messages synced.")
        const chip = within(inThread).getByText("Sync off")
        expect(
            within(inThread)
                .getByRole("button", { name: "View 7 messages" })
                .compareDocumentPosition(chip) & Node.DOCUMENT_POSITION_FOLLOWING,
        ).toBeTruthy()
        // Only a thread is kept by its channel's sync: the updates of a channel do not depend on it.
        expect(within(await row("# planning")).queryByText("Sync off")).toBeNull()
        await userEvent.hover(chip)
        expect(
            await screen.findByText(
                "This channel's sync is turned off, so new messages of this thread are not kept.",
            ),
        ).toBeTruthy()
    })

    it("lets someone who may not edit the item only read", async () => {
        answer([thread({ url: "" }), place()])
        renderPanel(<Discussions />, { canEdit: false })
        await row("# support")
        for (const one of screen.getAllByRole("switch"))
            expect((one as HTMLButtonElement).disabled).toBe(true)
        expect(screen.queryByRole("button", { name: "Link a channel" })).toBeNull()
        expect(screen.queryByRole("button", { name: /More for/ })).toBeNull()
    })

    it("says so when no chat service is connected or nothing is linked", async () => {
        answer([], [])
        const { unmount } = renderPanel(<Discussions />)
        expect(await screen.findByText(/No chat service is connected/)).toBeTruthy()
        expect(screen.queryByRole("button", { name: "Link a channel" })).toBeNull()
        unmount()
        answer([])
        renderPanel(<Discussions />)
        expect(await screen.findByText(/Link a channel, or mention/)).toBeTruthy()
        expect(screen.getByRole("button", { name: "Link a channel" })).toBeTruthy()
    })
})
