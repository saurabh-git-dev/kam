import { screen, waitFor, within } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { afterEach, describe, expect, it, vi } from "vitest"
import { discussionsApi } from "../../../../shared/api/hooks/subscriptions"
import { setShow, type Question } from "../../../../shared/lib/confirm"
import { AddChannel } from "./AddChannel"
import { ChannelMenu } from "./ChannelMenu"
import { ChannelSettings } from "./ChannelSettings"
import { detailsOf, show } from "./testing"

afterEach(() => {
    setShow(undefined)
    vi.restoreAllMocks()
})

describe("Managing a channel", () => {
    it("offers the fields that apply to what is kept, and saves them", async () => {
        const save = vi.spyOn(discussionsApi, "setDiscussionSync").mockResolvedValue()
        const close = vi.fn()
        show(<ChannelSettings channel={detailsOf({ sync: "off", messages: 0 })} close={close} />)
        expect(await screen.findByText("Channel settings")).toBeTruthy()
        // Nothing is or will be kept, so there is nothing to keep for a time or to bring in.
        expect(screen.queryByText("Keep messages for")).toBeNull()
        expect(screen.queryByText("Bring in earlier messages")).toBeNull()
        expect(screen.queryByText("Keep files")).toBeNull()
        await userEvent.click(screen.getByRole("button", { hidden: true, name: "Linked threads" }))
        expect(screen.getByText("Keep messages for")).toBeTruthy()
        expect(screen.queryByText("Bring in earlier messages")).toBeNull()
        await userEvent.click(screen.getByRole("button", { hidden: true, name: "Whole channel" }))
        expect(screen.getByText("Bring in earlier messages")).toBeTruthy()
        expect(screen.queryByText(/posts a notice/)).toBeNull()
        await userEvent.click(screen.getByRole("switch", { hidden: true, name: "Keep files" }))
        expect(screen.getByText(/Files kept already stay/)).toBeTruthy()
        await userEvent.click(screen.getByRole("button", { hidden: true, name: "Save" }))
        await waitFor(() =>
            expect(save).toHaveBeenCalledWith({
                channel: "c1",
                body: { sync: "channel", keepDays: null, keepFiles: false, importDays: 0 },
            }),
        )
        await waitFor(() => expect(close).toHaveBeenCalled())
    })

    it("keeps the dialog open with the refusal when the app is not in the channel", async () => {
        vi.spyOn(discussionsApi, "setDiscussionSync").mockRejectedValue(
            new Error("Acme's app is not in planning. Invite it in Slack, then save again."),
        )
        const close = vi.fn()
        show(<ChannelSettings channel={detailsOf({ sync: "thread" })} close={close} />)
        await userEvent.click(await screen.findByRole("button", { hidden: true, name: "Save" }))
        expect((await screen.findByRole("alert", { hidden: true })).textContent).toContain(
            "is not in planning",
        )
        expect(close).not.toHaveBeenCalled()
    })

    it("archives after saying what happens", async () => {
        const asked: Question[] = []
        setShow((question, go) => {
            asked.push(question)
            go()
        })
        const archive = vi.spyOn(discussionsApi, "archiveDiscussionChannel").mockResolvedValue()
        show(<ChannelMenu channel={detailsOf({ linkedItems: 2 })} openSettings={() => {}} />)
        await userEvent.click(
            await screen.findByRole("button", { hidden: true, name: "More for planning" }),
        )
        await userEvent.click(await screen.findByText("Archive…"))
        expect(asked[0].title).toBe("Archive planning?")
        expect(asked[0].list).toContain(
            "2 work items are linked to it: updates pause until the channel is restored, and linked threads stop being synced",
        )
        await waitFor(() => expect(archive).toHaveBeenCalledWith({ channel: "c1" }))
    })

    it("names no work items before archiving a channel that has none", async () => {
        const asked: Question[] = []
        setShow((question) => asked.push(question))
        show(<ChannelMenu channel={detailsOf()} openSettings={() => {}} />)
        await userEvent.click(
            await screen.findByRole("button", { hidden: true, name: "More for planning" }),
        )
        await userEvent.click(await screen.findByText("Archive…"))
        expect(asked[0].list?.join()).not.toContain("linked")
    })

    it.each(["thread", "channel"] as const)(
        "says before saving how many linked threads turning sync off leaves, from %s",
        async (sync) => {
            const warning = /2 linked threads will no longer get new messages in .+/
            show(
                <ChannelSettings channel={detailsOf({ sync, syncedThreads: 2 })} close={vi.fn()} />,
            )
            const off = await screen.findByRole("button", { hidden: true, name: "Off" })
            expect(screen.queryByText(warning)).toBeNull()
            await userEvent.click(off)
            // The updates posted to the channel do not depend on its sync.
            expect(screen.getByText(warning).textContent).toContain(
                "Updates of work items are still posted in the channel.",
            )
        },
    )

    it("says nothing of threads when none is linked", async () => {
        show(<ChannelSettings channel={detailsOf({ sync: "thread" })} close={vi.fn()} />)
        await userEvent.click(await screen.findByRole("button", { hidden: true, name: "Off" }))
        expect(screen.queryByText(/no longer get new messages/)).toBeNull()
    })

    it("names the chat service and offers only Close when there is no channel to add", async () => {
        vi.spyOn(discussionsApi, "listDiscussionPlaces").mockResolvedValue({ items: [], next: "" })
        show(<AddChannel open close={vi.fn()} />)
        expect(await screen.findByText(/to a channel in Slack first/)).toBeTruthy()
        expect(screen.queryByRole("button", { hidden: true, name: "Cancel" })).toBeNull()
        expect(screen.queryByRole("button", { hidden: true, name: "Add channel" })).toBeNull()
    })

    it("adds a channel the chat service reaches, with what to keep of it", async () => {
        vi.spyOn(discussionsApi, "listDiscussionPlaces").mockResolvedValue({
            items: [
                { source: "slack", key: "C8", name: "old", private: false, archivedId: "c8" },
                { source: "slack", key: "C9", name: "launch", private: true, archivedId: null },
            ],
            next: "",
        })
        const add = vi.spyOn(discussionsApi, "addDiscussionChannel").mockResolvedValue({ id: "c9" })
        const close = vi.fn()
        show(<AddChannel open close={close} />)
        expect(
            (
                (await screen.findByRole("button", {
                    hidden: true,
                    name: "Add channel",
                })) as HTMLButtonElement
            ).disabled,
        ).toBe(true)
        await userEvent.click(await screen.findByRole("button", { hidden: true, name: "Channel" }))
        // Each channel has the mark of its chat service, a private one its lock, and one archived here its own group.
        const launch = await screen.findByRole("option", { hidden: true, name: /launch/ })
        const old = screen.getByRole("option", { hidden: true, name: /old/ })
        expect(within(launch).getByLabelText("Slack", { selector: "span" })).toBeTruthy()
        expect(within(launch).getByLabelText("Private")).toBeTruthy()
        expect(within(old).queryByLabelText("Private")).toBeNull()
        const archived = screen.getByText("Archived here: comes back with its messages")
        expect(
            launch.compareDocumentPosition(archived) & Node.DOCUMENT_POSITION_FOLLOWING,
        ).toBeTruthy()
        expect(
            archived.compareDocumentPosition(old) & Node.DOCUMENT_POSITION_FOLLOWING,
        ).toBeTruthy()
        await userEvent.click(launch)
        expect(
            within(screen.getByRole("button", { hidden: true, name: "Channel" })).getByLabelText(
                "Slack",
                { selector: "span" },
            ),
        ).toBeTruthy()
        await userEvent.click(screen.getByRole("button", { hidden: true, name: "Add channel" }))
        await waitFor(() =>
            expect(add).toHaveBeenCalledWith({
                body: {
                    source: "slack",
                    key: "C9",
                    sync: "channel",
                    keepDays: null,
                    keepFiles: true,
                    importDays: 0,
                },
            }),
        )
        await waitFor(() => expect(close).toHaveBeenCalled())
    })
})
