import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { render, screen, waitFor, within } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { afterEach, describe, expect, it, vi } from "vitest"
import type { NotificationPreferencesAnswer, Rule } from "@kam/api"
import { inboxApi } from "../../../../shared/api/hooks/inbox"
import { Notifications } from "."

// The parts of other features on this page are not what is tested here.
vi.mock("../../../projects/useProjects", () => ({ useProjects: () => ({ data: [] }) }))
vi.mock("../../../integrations/Integrations", () => ({
    useDelivery: () => ({ data: undefined }),
    PushDevice: () => null,
}))
vi.mock("../../../integrations/SlackPersonalAccount", () => ({
    useSlackAccount: () => ({
        status: {
            isPending: false,
            data: { available: true, memberId: "", notifications: false, teamName: "Team" },
            refetch: vi.fn(),
        },
    }),
}))
vi.mock("../../TimeZone", () => ({ TimeZone: () => null }))
vi.mock("../../QuietHours", () => ({ QuietHours: () => <p>Quiet hours here</p> }))
vi.mock("../../LiveChangeSettings", () => ({ LiveChangeSettings: () => null }))

afterEach(() => vi.restoreAllMocks())

const rule: Rule = {
    everyMinutes: 0,
    events: ["comment"],
    priorities: [],
    relations: [],
    projects: [],
}
const answer: NotificationPreferencesAnswer = {
    emailAvailable: true,
    events: [],
    places: (["inbox", "slack", "email", "web"] as const).map((provider) => ({
        provider,
        rules: provider === "inbox" ? [rule] : [],
        defaultRules: [rule],
        customized: false,
    })),
    quiet: {
        days: [1, 2, 3, 4, 5],
        enabled: false,
        start: "22:00",
        end: "07:00",
        quietUntil: null,
        snoozedUntil: null,
        timeZone: "UTC",
        urgentThrough: false,
    },
}

function show() {
    vi.spyOn(inboxApi, "notificationPreferences").mockResolvedValue(answer)
    render(
        <QueryClientProvider
            client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
        >
            <Notifications workspace="w" email="ada@example.com" />
        </QueryClientProvider>,
    )
}

describe("The notification settings", () => {
    it("say first where each place stands, and open a place from there", async () => {
        show()
        const now = await screen.findByRole("list", { name: "Where you are told now" })
        expect(within(now).getByRole("button", { name: /Inbox: right away/ })).toBeTruthy()
        expect(within(now).getByRole("button", { name: /Quiet hours: off/ })).toBeTruthy()
        await userEvent.click(within(now).getByRole("button", { name: /Quiet hours/ }))
        expect(await screen.findByText("Quiet hours here")).toBeTruthy()
    })

    it("show a rule with its actions as icons and its filters folded away", async () => {
        show()
        const card = await screen.findByRole("region", { name: "Rule 1" })
        expect(within(card).getByRole("button", { name: "Remove rule" })).toBeTruthy()
        const filters = within(card).getByRole("button", { name: "Filters: none" })
        expect(filters.getAttribute("aria-expanded")).toBe("false")
    })

    it("saves a new rule as it is added", async () => {
        const saved = vi
            .spyOn(inboxApi, "setNotificationPlace")
            .mockResolvedValue(undefined as never)
        show()
        await userEvent.click(await screen.findByRole("button", { name: /Add a rule/ }))
        await waitFor(() => expect(saved).toHaveBeenCalled())
        expect(saved.mock.calls[0][0]).toMatchObject({ provider: "inbox" })
        expect(saved.mock.calls[0][0].body.rules).toHaveLength(2)
    })

    it("give the steps to get Slack messages while Slack is not linked", async () => {
        show()
        await userEvent.click(await screen.findByRole("tab", { name: "Slack" }))
        const steps = await screen.findByRole("list", { name: "Get Slack messages" })
        expect(within(steps).getAllByRole("listitem")).toHaveLength(3)
        expect(screen.getByRole("link", { name: "Link Slack" })).toBeTruthy()
    })
})
