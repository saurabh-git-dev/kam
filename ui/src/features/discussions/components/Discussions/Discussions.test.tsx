import { screen, waitFor, within } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { afterEach, describe, expect, it, vi } from "vitest"
import { discussionsApi } from "../../../../shared/api/hooks/subscriptions"
import { Discussions } from "."
import { answers, channelOf, detailsOf, messageOf, show } from "./testing"

afterEach(() => vi.restoreAllMocks())

describe("The Discussions page", () => {
    it("says that no chat service is connected, and offers the setup to who may do it", async () => {
        answers({ channels: [], connected: false })
        const page = show(<Discussions />)
        expect(await screen.findByText("No chat service is connected.")).toBeTruthy()
        expect(screen.queryByText("Set up Slack")).toBeNull()
        page.unmount()
        show(<Discussions />, ["integrations.manage"])
        const setup = await screen.findByText("Set up Slack")
        expect(setup.closest("a")?.getAttribute("href")).toBe("/settings/integrations/slack")
    })

    it("gives who manages discussions the steps to keep a first channel", async () => {
        answers({ channels: [] })
        show(<Discussions />, ["discussions.manage"])
        const steps = await screen.findByRole("list", { name: "Keep a first channel" })
        expect(within(steps).getAllByRole("listitem")).toHaveLength(2)
        expect(within(steps).getByRole("button", { name: "Add a channel" })).toBeTruthy()
    })

    it("tells someone who is in no channel how to get into one, without naming a channel", async () => {
        answers({ channels: [], accountLinked: false })
        show(<Discussions />)
        const steps = await screen.findByRole("list", { name: "Read a channel" })
        expect(steps.textContent).toContain("Link your Slack account")
        expect(screen.queryByRole("button", { name: "Add a channel" })).toBeNull()
        expect(screen.queryByRole("navigation", { name: "Channels" })).toBeNull()
    })

    it("lists the channels kept whole, and folds the others under More with a chip for what is kept", async () => {
        answers({
            channels: [
                channelOf(),
                channelOf({ id: "c2", name: "support", sync: "thread" }),
                channelOf({ id: "c3", name: "random", sync: "off" }),
                channelOf({ id: "c4", name: "old-launch", archived: true }),
                channelOf({ id: "c5", name: "finance", member: false }),
            ],
        })
        show(<Discussions />, ["discussions.manage"])
        const list = await screen.findByRole("navigation", { name: "Channels" })
        expect(
            within(list)
                .getAllByRole("link")
                .map((one) => one.textContent),
        ).toEqual(["planningSynced"])
        expect(within(list).getByRole("button", { name: "Add" })).toBeTruthy()
        await userEvent.click(within(list).getByRole("button", { name: "More" }))
        // One list under More, each channel with a chip for what is kept of it.
        expect(
            within(list)
                .getAllByRole("link")
                .map((one) => one.textContent),
        ).toEqual([
            "planningSynced",
            "supportSync threads",
            "randomSync off",
            "old-launchArchived",
            "financeNot a member",
        ])
        expect(within(list).getByText("finance").closest("a")?.getAttribute("href")).toBe(
            "/discussions?channel=c5",
        )
        // Every channel in the list has the mark of its chat service, those under More and the archived one too.
        for (const link of within(list).getAllByRole("link"))
            expect(within(link).getByRole("img", { name: "Slack" })).toBeTruthy()
    })

    it("shows a channel's messages by thread, with who wrote them and kam's own entries", async () => {
        const item = {
            projectKey: "ATL",
            number: 7,
            title: "Fix login",
            state: "In progress",
            stateGroup: "started",
            stateIcon: "progress",
        }
        answers({
            threads: [
                {
                    key: "1.1",
                    folded: 6,
                    messages: [
                        messageOf("1.1", "The deploy window moved", {
                            editedAt: "2026-12-20T10:05:00Z",
                        }),
                        messageOf("1.2", "Fine with me", {
                            author: { name: "sam.guest", kind: "person", personId: null },
                        }),
                        messageOf("1.9", "Deployed", {
                            author: { name: "Deploy Bot", kind: "app", personId: null },
                        }),
                        messageOf("1.10", "ATL-7 moved to In progress", { aboutItem: true, item }),
                    ],
                },
                {
                    key: "2.1",
                    folded: 0,
                    messages: [messageOf("2.1", "Next day", { sentAt: "2026-12-21T09:00:00Z" })],
                },
            ],
        })
        const whole = vi.spyOn(discussionsApi, "showDiscussionThread").mockResolvedValue({
            key: "1.1",
            folded: 0,
            messages: [
                messageOf("1.1", "The deploy window moved"),
                messageOf("1.5", "A reply between"),
            ],
        })
        show(<Discussions />)
        expect(await screen.findByText("The deploy window moved")).toBeTruthy()
        expect(screen.getByRole("heading", { name: "planning" })).toBeTruthy()
        expect(screen.getByText(/Slack · Whole channel/)).toBeTruthy()
        expect(screen.getByText(/· edited/)).toBeTruthy()
        // An account that is linked to nobody is named as the chat service names it, an app is marked.
        expect(screen.getByText("sam.guest").closest("p")?.textContent).toContain("Slack")
        expect(screen.getByText("Deploy Bot").closest("p")?.textContent).toContain("App")
        expect(screen.getByText("Fix login").closest("a")?.getAttribute("href")).toBe(
            "/projects/ATL?item=ATL-7",
        )
        expect(screen.getByText(/You can only read here/)).toBeTruthy()
        expect(screen.getByText("Open in Slack").closest("a")?.getAttribute("href")).toBe(
            "https://app.slack.com/archives/C1",
        )
        expect(screen.queryByRole("textbox")).toBeNull()
        await userEvent.click(screen.getByRole("button", { name: "Show 6 more replies" }))
        expect(await screen.findByText("A reply between")).toBeTruthy()
        expect(whole).toHaveBeenCalledWith({ channel: "c1", thread: "1.1" }, expect.anything())
    })

    it("loads earlier messages over the newer ones", async () => {
        const read = answers()
        read.mockImplementation(async ({ cursor }) =>
            cursor
                ? {
                      items: [{ key: "0.1", folded: 0, messages: [messageOf("0.1", "Earlier")] }],
                      next: "",
                  }
                : {
                      items: [{ key: "1.1", folded: 0, messages: [messageOf("1.1", "Later")] }],
                      next: "n1",
                  },
        )
        show(<Discussions />)
        await userEvent.click(await screen.findByRole("button", { name: "Show earlier messages" }))
        const earlier = await screen.findByText("Earlier")
        expect(
            earlier.compareDocumentPosition(screen.getByText("Later")) &
                Node.DOCUMENT_POSITION_FOLLOWING,
        ).toBeTruthy()
        expect(screen.queryByRole("button", { name: "Show earlier messages" })).toBeNull()
    })

    it("shows no message of a channel that who manages is not in, and lets them add themselves", async () => {
        const read = answers({
            channels: [channelOf({ member: false })],
            details: detailsOf({ member: false }),
        })
        const add = vi.spyOn(discussionsApi, "addDiscussionMember").mockResolvedValue()
        show(<Discussions />, ["discussions.manage"], "c1")
        await userEvent.click(await screen.findByRole("button", { name: "Add myself" }))
        await waitFor(() =>
            expect(add).toHaveBeenCalledWith({ channel: "c1", body: { personId: "p1" } }),
        )
        expect(read).not.toHaveBeenCalled()
    })

    it("says why a channel is not up to date", async () => {
        answers({
            details: detailsOf({
                unreachable: true,
                unreachableAt: "2026-12-22T10:00:00Z",
                importing: true,
                oldestAt: "2026-11-02T10:00:00Z",
            }),
        })
        const page = show(<Discussions />)
        expect(await screen.findByText("Slack no longer reaches this channel")).toBeTruthy()
        expect(
            screen.getByRole("progressbar", { name: "Bringing in earlier messages" }),
        ).toBeTruthy()
        page.unmount()
        const archived = detailsOf({
            archived: true,
            archivedAt: "2026-12-24T10:00:00Z",
            sync: "off",
        })
        answers({
            details: archived,
            places: [
                {
                    source: "slack",
                    key: "C1",
                    name: "planning",
                    private: false,
                    archivedId: archived.id,
                },
            ],
        })
        const back = show(<Discussions />, ["discussions.manage"])
        expect(await screen.findByText(/^Archived on/)).toBeTruthy()
        expect(await screen.findByRole("button", { name: "Turn sync on…" })).toBeTruthy()
        expect(screen.queryByText("Slack no longer reaches this channel")).toBeNull()
        back.unmount()
        // Slack is connected to another workspace, or the app is no longer in the channel: sync is not offered.
        answers({ details: archived })
        show(<Discussions />, ["discussions.manage"])
        expect(await screen.findByText(/^It can come back when Slack is connected/)).toBeTruthy()
        expect(screen.queryByRole("button", { name: "Turn sync on…" })).toBeNull()
        expect(screen.queryByRole("button", { name: "More for planning" })).toBeNull()
    })

    it("answers a channel that cannot be read as one that is not there", async () => {
        answers()
        vi.spyOn(discussionsApi, "showDiscussionChannel").mockRejectedValue(new Error("Not found"))
        show(<Discussions />, [], "gone")
        expect((await screen.findByRole("alert")).textContent).toBe("Not found")
    })
})
