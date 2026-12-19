import { fireEvent, screen, waitFor } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { afterEach, describe, expect, it, vi } from "vitest"
import type { AccountStatusAnswer } from "@kam/api"
import { slackApi } from "../../shared/api/hooks/slack"
import { Refused } from "../../shared/lib/request"
import { renderPage } from "./components/testing"
import { SlackPersonalAccount } from "./SlackPersonalAccount"

const status = (change: Partial<AccountStatusAnswer> = {}): AccountStatusAnswer => ({
    available: true,
    codePending: false,
    memberId: null,
    notifications: false,
    signInReady: true,
    teamId: "T1",
    teamName: "Team",
    ...change,
})

afterEach(() => vi.restoreAllMocks())

describe("someone's Slack account", () => {
    it("offers Sign in with Slack and the command to copy while it is not linked", async () => {
        vi.spyOn(slackApi, "accountStatus").mockResolvedValue(status())
        renderPage(<SlackPersonalAccount workspace="default" />)
        expect(await screen.findByRole("button", { name: "Sign in with Slack" })).toBeTruthy()
        expect(screen.getByRole("button", { name: "Copy the command" })).toBeTruthy()
        expect(screen.queryByRole("button", { name: "Use a linking code" })).toBeNull()
    })

    it("sends a linking code and says a refusal in this page's words", async () => {
        vi.spyOn(slackApi, "accountStatus").mockResolvedValue(status({ signInReady: false }))
        const start = vi
            .spyOn(slackApi, "startAccountLink")
            .mockRejectedValue(new Refused(429, "Too many"))
        renderPage(<SlackPersonalAccount workspace="default" />)
        await userEvent.click(await screen.findByRole("button", { name: "Use a linking code" }))
        fireEvent.change(screen.getByLabelText("Slack member ID"), { target: { value: "U1" } })
        await userEvent.click(screen.getByRole("button", { name: "Send linking code in Slack" }))
        await waitFor(() => expect(start).toHaveBeenCalled())
        expect((await screen.findByRole("alert")).textContent).toBe(
            "Wait a minute before requesting another code.",
        )
    })

    it("turns direct messages on for a linked account and reads it again", async () => {
        const read = vi
            .spyOn(slackApi, "accountStatus")
            .mockResolvedValue(status({ memberId: "U1" }))
        const set = vi.spyOn(slackApi, "setNotifications").mockResolvedValue()
        renderPage(<SlackPersonalAccount workspace="default" />)
        await userEvent.click(
            await screen.findByRole("checkbox", { name: /Allow direct messages/ }),
        )
        await waitFor(() => expect(set).toHaveBeenCalled())
        await waitFor(() => expect(read).toHaveBeenCalledTimes(2))
    })
})
