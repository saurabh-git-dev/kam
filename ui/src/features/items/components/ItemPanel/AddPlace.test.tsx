import { screen, waitFor, within } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"
import { authApi } from "../../../../shared/api/hooks/auth"
import { discussionsApi } from "../../../../shared/api/hooks/subscriptions"
import { Subscriptions } from "./Subscriptions"
import { renderPanel } from "./testing"

const found = {
    channels: [
        { source: "slack", key: "C1", name: "design", private: false },
        { source: "slack", key: "C2", name: "marketing", private: true },
    ],
    threads: [{ linkId: 9, source: "slack", channel: "planning", member: true }],
}

// jsdom has no Popover API, so what is in an open dialog counts as hidden.
const hidden = { hidden: true }

async function openDialog(places: typeof found) {
    vi.spyOn(discussionsApi, "listSubscriptionPlaces").mockResolvedValue(places as never)
    renderPanel(<Subscriptions />)
    await userEvent.click(await screen.findByRole("button", { name: "Add a place" }))
}

beforeEach(() => {
    vi.spyOn(authApi, "showMe").mockResolvedValue({ id: "p1", permissions: [] } as never)
    vi.spyOn(discussionsApi, "listItemSubscriptions").mockResolvedValue({
        connected: true,
        items: [],
    } as never)
})
afterEach(() => vi.restoreAllMocks())

describe("Adding a place to an open item", () => {
    it("asks for the places only when the dialog opens", async () => {
        const places = vi
            .spyOn(discussionsApi, "listSubscriptionPlaces")
            .mockResolvedValue(found as never)
        renderPanel(<Subscriptions />)
        const add = await screen.findByRole("button", { name: "Add a place" })
        expect(places).not.toHaveBeenCalled()
        await userEvent.click(add)
        await waitFor(() => expect(places).toHaveBeenCalledTimes(1))
    })

    it("subscribes the item to the chosen channel, with comments unless turned off", async () => {
        const subscribe = vi
            .spyOn(discussionsApi, "subscribeItem")
            .mockResolvedValue(undefined as never)
        await openDialog(found)
        const post = await screen.findByRole("button", { name: "Post updates", ...hidden })
        expect((post as HTMLButtonElement).disabled).toBe(true)
        await userEvent.click(screen.getByRole("button", { name: "Place", ...hidden }))
        await userEvent.click(await screen.findByRole("button", { name: "# design", ...hidden }))
        expect(
            screen.getByText(
                /Everyone in # design will see ATL-7's key, title, status and assignee/,
            ),
        ).toBeTruthy()
        await userEvent.click(screen.getByRole("switch", { name: /Comments too/, ...hidden }))
        await userEvent.click(
            screen.getByRole("button", { name: "Post updates in # design", ...hidden }),
        )
        expect(subscribe.mock.calls[0][0]).toMatchObject({
            item: "i1",
            body: { source: "slack", channel: "C1", comments: false },
        })
    })

    it("marks each place with its chat service and a private channel as private, in two groups", async () => {
        await openDialog(found)
        await userEvent.click(await screen.findByRole("button", { name: "Place", ...hidden }))
        const design = await screen.findByRole("button", { name: "# design", ...hidden })
        const marketing = screen.getByRole("button", { name: "# marketing", ...hidden })
        expect(within(design).getByLabelText("Slack", { selector: "span" })).toBeTruthy()
        expect(within(design).queryByLabelText("Private")).toBeNull()
        expect(within(marketing).getByLabelText("Private")).toBeTruthy()
        const headings = [
            screen.getByText("Channels"),
            screen.getByText("Linked threads of this item"),
        ]
        expect(
            headings[0].compareDocumentPosition(design) & Node.DOCUMENT_POSITION_FOLLOWING,
        ).toBeTruthy()
        expect(
            marketing.compareDocumentPosition(headings[1]) & Node.DOCUMENT_POSITION_FOLLOWING,
        ).toBeTruthy()
    })

    it("subscribes a linked thread by its link", async () => {
        const subscribe = vi
            .spyOn(discussionsApi, "subscribeItem")
            .mockResolvedValue(undefined as never)
        await openDialog(found)
        await userEvent.click(await screen.findByRole("button", { name: "Place", ...hidden }))
        await userEvent.click(
            await screen.findByRole("button", { name: "A thread in # planning", ...hidden }),
        )
        expect(screen.getByText("New comments are posted as replies in the thread.")).toBeTruthy()
        await userEvent.click(
            screen.getByRole("button", {
                name: "Post updates in A thread in # planning",
                ...hidden,
            }),
        )
        expect(subscribe.mock.calls[0][0]).toMatchObject({ body: { linkId: 9, comments: true } })
    })

    it("keeps the dialog open and says why when the place is refused", async () => {
        vi.spyOn(discussionsApi, "subscribeItem").mockRejectedValue(
            new Error("That channel can no longer be chosen."),
        )
        await openDialog(found)
        await userEvent.click(await screen.findByRole("button", { name: "Place", ...hidden }))
        await userEvent.click(await screen.findByRole("button", { name: "# marketing", ...hidden }))
        await userEvent.click(
            screen.getByRole("button", { name: "Post updates in # marketing", ...hidden }),
        )
        expect(await screen.findByText("That channel can no longer be chosen.")).toBeTruthy()
        expect(screen.getByRole("button", { name: "Place", ...hidden })).toBeTruthy()
    })

    it("says what to do when there is no channel to choose", async () => {
        await openDialog({ channels: [], threads: [] })
        expect(await screen.findByText(/There is no channel to choose/)).toBeTruthy()
        expect(screen.getByText(/Invite kam's app to a channel in Slack/)).toBeTruthy()
        expect(screen.queryByRole("button", { name: "Place", ...hidden })).toBeNull()
    })
})
