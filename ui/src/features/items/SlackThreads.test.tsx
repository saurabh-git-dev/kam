import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { render, screen, waitFor } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"
import { slackApi } from "../../shared/api/hooks/slack"
import { discussionsApi } from "../../shared/api/hooks/subscriptions"
import { SlackThreads } from "./SlackThreads"

const thread = {
    id: 3,
    channel: "launch",
    url: "https://slack.test/t/3",
    linkedBy: "Ada",
    linkedAt: "2026-01-02T10:00:00Z",
    updates: false,
    shared: [],
}

function show(canEdit: boolean) {
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
    render(
        <QueryClientProvider client={client}>
            <SlackThreads itemURL="/api/projects/ATL/items/i1" canEdit={canEdit} />
        </QueryClientProvider>,
    )
}

beforeEach(() => {
    vi.spyOn(discussionsApi, "listItemSubscriptions").mockResolvedValue({
        connected: true,
        items: [],
    } as never)
})
afterEach(() => vi.restoreAllMocks())

describe("The Slack threads of an item", () => {
    it("turns a thread's updates on and off as a subscription of the item", async () => {
        const subscription = { id: 8, linkId: 3 }
        vi.spyOn(slackApi, "listItemThreads")
            .mockResolvedValueOnce({ items: [thread] } as never)
            .mockResolvedValue({ items: [{ ...thread, updates: true }] } as never)
        vi.spyOn(discussionsApi, "listItemSubscriptions")
            .mockResolvedValueOnce({ connected: true, items: [] } as never)
            .mockResolvedValue({ connected: true, items: [subscription] } as never)
        const add = vi.spyOn(discussionsApi, "subscribeItem").mockResolvedValue(undefined as never)
        const remove = vi
            .spyOn(discussionsApi, "unsubscribeItem")
            .mockResolvedValue(undefined as never)
        show(true)
        await userEvent.click(await screen.findByRole("checkbox", { checked: false }))
        expect(add.mock.calls[0][0]).toMatchObject({ item: "i1", body: { linkId: 3 } })
        await userEvent.click(await screen.findByRole("checkbox", { checked: true }))
        expect(remove.mock.calls[0][0]).toMatchObject({ item: "i1", subscription: "8" })
    })

    it("unlinks a thread and reads the threads again", async () => {
        const list = vi
            .spyOn(slackApi, "listItemThreads")
            .mockResolvedValue({ items: [thread] } as never)
        const unlink = vi.spyOn(slackApi, "unlinkThread").mockResolvedValue(undefined as never)
        show(true)
        await userEvent.click(await screen.findByRole("button", { name: "Unlink #launch" }))
        expect(unlink.mock.calls[0][0]).toMatchObject({ thread: "3" })
        await waitFor(() => expect(list).toHaveBeenCalledTimes(2))
    })

    it("shows the thread without changes to someone who can't edit", async () => {
        vi.spyOn(slackApi, "listItemThreads").mockResolvedValue({ items: [thread] } as never)
        show(false)
        expect(await screen.findByRole("link", { name: /#launch/ })).toBeTruthy()
        expect(screen.queryByRole("button", { name: "Unlink #launch" })).toBeNull()
        expect(screen.queryByRole("checkbox")).toBeNull()
    })
})
