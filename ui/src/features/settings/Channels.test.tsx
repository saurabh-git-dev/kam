import type { ChannelInfo } from "@kam/api"
import { screen, waitFor, within } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { afterEach, describe, expect, it, vi } from "vitest"
import { inboxApi } from "../../shared/api/hooks/inbox"
import { renderPage } from "../integrations/components/testing"
import { Channels } from "./Channels"

afterEach(() => vi.restoreAllMocks())

const channel = (key: string, name: string, change: Partial<ChannelInfo> = {}): ChannelInfo => ({
    key,
    name,
    alwaysOn: false,
    ready: true,
    enabled: true,
    needsAccount: false,
    notes: true,
    leastMinutes: 0,
    bundle: "all",
    digests: [],
    ...change,
})

describe("the channels of the workspace", () => {
    it("keep the inbox on without a switch, say what is not set up and switch the others", async () => {
        vi.spyOn(inboxApi, "channels").mockResolvedValue({
            items: [
                channel("inbox", "Inbox", { alwaysOn: true }),
                channel("email", "Email", { leastMinutes: 15, ready: false }),
                channel("web", "Web push"),
            ],
            next: "",
        })
        const save = vi.spyOn(inboxApi, "setDelivery").mockResolvedValue()
        renderPage(<Channels />)
        const list = await screen.findByRole("list", { name: "Channels" })
        const [inbox, email, web] = within(list).getAllByRole("listitem")
        expect(within(inbox).queryByRole("switch")).toBeNull()
        expect(within(email).getByText("Email is not configured.")).toBeTruthy()
        expect(within(email).getByRole("link", { name: "Set it up" }).getAttribute("href")).toBe(
            "/settings/delivery?tab=email",
        )
        await userEvent.click(within(web).getByRole("switch", { name: "Use Web push" }))
        await waitFor(() =>
            expect(save).toHaveBeenCalledWith({ body: { provider: "web", enabled: false } }),
        )
    })
})
