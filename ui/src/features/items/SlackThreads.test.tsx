import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { render, screen, waitFor } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { afterEach, describe, expect, it, vi } from "vitest"
import { slackApi } from "../../shared/api/hooks/slack"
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

afterEach(() => vi.restoreAllMocks())

describe("The Slack threads of an item", () => {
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
