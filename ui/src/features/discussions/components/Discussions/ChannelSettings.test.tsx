import { screen, waitFor } from "@testing-library/react"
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
        await userEvent.click(screen.getByRole("button", { hidden: true, name: "Linked threads" }))
        expect(screen.getByText("Keep messages for")).toBeTruthy()
        expect(screen.queryByText("Bring in earlier messages")).toBeNull()
        await userEvent.click(screen.getByRole("button", { hidden: true, name: "Whole channel" }))
        expect(screen.getByText("Bring in earlier messages")).toBeTruthy()
        expect(screen.getByText(/Slack posts a notice in the channel/)).toBeTruthy()
        await userEvent.click(screen.getByRole("button", { hidden: true, name: "Save" }))
        await waitFor(() =>
            expect(save).toHaveBeenCalledWith({
                channel: "c1",
                body: { sync: "channel", keepDays: null, importDays: 0 },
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
        show(<ChannelMenu channel={detailsOf({ subscribedItems: 2 })} openSettings={() => {}} />)
        await userEvent.click(
            await screen.findByRole("button", { hidden: true, name: "More for planning" }),
        )
        await userEvent.click(await screen.findByText("Archive…"))
        expect(asked[0].title).toBe("Archive planning?")
        expect(asked[0].list).toContain("2 work items no longer post their changes there")
        await waitFor(() => expect(archive).toHaveBeenCalledWith({ channel: "c1" }))
    })

    it("adds a channel the chat service reaches, with what to keep of it", async () => {
        vi.spyOn(discussionsApi, "listDiscussionPlaces").mockResolvedValue({
            items: [{ source: "slack", key: "C9", name: "launch" }],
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
        await userEvent.click(await screen.findByText("launch"))
        await userEvent.click(screen.getByRole("button", { hidden: true, name: "Add channel" }))
        await waitFor(() =>
            expect(add).toHaveBeenCalledWith({
                body: {
                    source: "slack",
                    key: "C9",
                    sync: "channel",
                    keepDays: null,
                    importDays: 0,
                },
            }),
        )
        await waitFor(() => expect(close).toHaveBeenCalled())
    })
})
