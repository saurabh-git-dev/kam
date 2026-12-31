import type { ItemLink } from "@kam/api"
import { screen, waitFor, within } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"
import { authApi } from "../../shared/api/hooks/auth"
import { discussionsApi } from "../../shared/api/hooks/subscriptions"
import { setShow, type Question } from "../../shared/lib/confirm"
import { messageOf } from "../discussions/components/Discussions/testing"
import { renderPanel } from "./components/ItemPanel/testing"
import { LinkedThreads } from "./LinkedThreads"

const link = (change: Partial<ItemLink> = {}): ItemLink => ({
    id: 3,
    kind: "thread",
    source: "slack",
    member: true,
    channelId: "c1",
    channelName: "launch",
    thread: "1.1",
    url: "https://slack.test/t/3",
    linkedBy: "Ada",
    linkedAt: "2026-01-02T10:00:00Z",
    synced: false,
    withChannel: false,
    keepsThread: false,
    importing: false,
    archived: false,
    messages: 0,
    updates: false,
    shared: [],
    ...change,
})

const list = (items: ItemLink[]) =>
    vi.spyOn(discussionsApi, "listItemDiscussionLinks").mockResolvedValue({ items, next: "" })

let asked: Question[]

beforeEach(() => {
    asked = []
    setShow((question, go) => {
        asked.push(question)
        go()
    })
    vi.spyOn(authApi, "showMe").mockResolvedValue({ id: "p1", permissions: [] } as never)
    vi.spyOn(discussionsApi, "listItemSubscriptions").mockResolvedValue({
        connected: true,
        items: [],
    })
})
afterEach(() => {
    setShow(undefined)
    vi.restoreAllMocks()
})

describe("The linked threads of an open item", () => {
    it("keeps a thread's messages after asking, and stops without asking", async () => {
        list([link({ synced: true })]).mockResolvedValueOnce({ items: [link()], next: "" })
        const sync = vi.spyOn(discussionsApi, "setDiscussionLinkSync").mockResolvedValue()
        renderPanel(<LinkedThreads />)
        const keep = await screen.findByRole("switch", {
            name: "Keep the messages of A thread in # launch",
        })
        await userEvent.click(keep)
        expect(asked[0].about).toContain("Members of # launch can then read the thread")
        await waitFor(() =>
            expect(sync.mock.calls[0][0]).toMatchObject({ link: "3", body: { synced: true } }),
        )
        await userEvent.click(await screen.findByRole("switch", { checked: true }))
        await waitFor(() =>
            expect(sync.mock.calls[1][0]).toMatchObject({ link: "3", body: { synced: false } }),
        )
        expect(asked).toHaveLength(1)
    })

    it("asks only for the first thread kept of a channel", async () => {
        list([link({ keepsThread: true })])
        const sync = vi.spyOn(discussionsApi, "setDiscussionLinkSync").mockResolvedValue()
        renderPanel(<LinkedThreads />)
        await userEvent.click(
            await screen.findByRole("switch", {
                name: "Keep the messages of A thread in # launch",
            }),
        )
        await waitFor(() =>
            expect(sync.mock.calls[0][0]).toMatchObject({ link: "3", body: { synced: true } }),
        )
        expect(asked).toHaveLength(0)
        // The row names the chat service the thread is in.
        expect(screen.getByRole("img", { name: "Slack" })).toBeTruthy()
    })

    it("shows the messages kept of a thread when asked, to read only", async () => {
        list([link({ synced: true, messages: 2 })])
        const read = vi.spyOn(discussionsApi, "showDiscussionThread").mockResolvedValue({
            key: "1.1",
            folded: 0,
            messages: [messageOf("1.1", "Login fails on Safari"), messageOf("1.2", "Looking")],
        })
        renderPanel(<LinkedThreads />)
        const show = await screen.findByRole("button", { name: "Show 2 messages" })
        expect(read).not.toHaveBeenCalled()
        await userEvent.click(show)
        expect(await screen.findByText("Login fails on Safari")).toBeTruthy()
        expect(read).toHaveBeenCalledWith({ channel: "c1", thread: "1.1" }, expect.anything())
        expect(screen.queryByRole("textbox")).toBeNull()
    })

    it("has no switch for a thread whose channel is kept whole", async () => {
        list([link({ withChannel: true, messages: 4 })])
        renderPanel(<LinkedThreads />)
        expect(await screen.findByText("Kept with its channel.")).toBeTruthy()
        expect(screen.queryByRole("switch")).toBeNull()
        expect(screen.getByRole("button", { name: "Show 4 messages" })).toBeTruthy()
    })

    it("shows nothing of a thread in a channel the reader is not in", async () => {
        list([
            link({
                member: false,
                channelId: null,
                channelName: "",
                thread: "",
                url: "",
                messages: 0,
            }),
        ])
        renderPanel(<LinkedThreads />)
        const row = within(await screen.findByRole("list")).getByRole("listitem")
        expect(row.querySelector("strong")?.textContent?.trim()).toBe(
            "A thread in a channel you are not in",
        )
        expect(within(row).queryByRole("link")).toBeNull()
        expect(within(row).queryByRole("switch")).toBeNull()
        expect(within(row).queryByRole("button", { name: /updates/i })).toBeNull()
    })

    it("leads to the item's updates, or offers to post them in the thread", async () => {
        const setTab = vi.fn()
        list([link({ updates: true }), link({ id: 4, channelName: "support" })])
        vi.spyOn(discussionsApi, "listSubscriptionPlaces").mockResolvedValue({
            channels: [],
            threads: [{ linkId: 4, source: "slack", channel: "support", member: true }],
        })
        renderPanel(<LinkedThreads />, { setTab })
        await userEvent.click(await screen.findByRole("button", { name: "Updates on" }))
        expect(setTab).toHaveBeenCalledWith("Subscriptions")
        await userEvent.click(screen.getByRole("button", { name: "Post updates here…" }))
        // The dialog opens with the thread chosen, so its warning is read before anything is posted.
        expect(
            await screen.findByRole("button", {
                name: "Post updates in A thread in # support",
                hidden: true,
            }),
        ).toBeTruthy()
    })

    it("unlinks for someone who may edit, and offers no change to someone who may not", async () => {
        const read = list([link()])
        const unlink = vi.spyOn(discussionsApi, "removeItemDiscussionLink").mockResolvedValue()
        const panel = renderPanel(<LinkedThreads />)
        await userEvent.click(
            await screen.findByRole("button", { name: "Unlink A thread in # launch" }),
        )
        expect(unlink.mock.calls[0][0]).toMatchObject({ link: "3" })
        await waitFor(() => expect(read).toHaveBeenCalledTimes(2))
        panel.unmount()
        renderPanel(<LinkedThreads />, { canEdit: false })
        expect(await screen.findByRole("link", { name: /A thread in # launch/ })).toBeTruthy()
        expect(screen.queryByRole("button", { name: /Unlink/ })).toBeNull()
        expect(screen.queryByRole("switch")).toBeNull()
        expect(screen.queryByRole("button", { name: "Post updates here…" })).toBeNull()
    })
})
