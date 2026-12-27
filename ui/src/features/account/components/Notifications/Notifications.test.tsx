import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { render, screen, waitFor, within } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { afterEach, describe, expect, it, vi } from "vitest"
import type { ChannelInfo, NotificationPreferencesAnswer, Rule } from "@kam/api"
import { inboxApi } from "../../../../shared/api/hooks/inbox"
import { Notifications } from "."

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

afterEach(() => vi.restoreAllMocks())

const rule: Rule = {
    schedule: "every_minute",
    minutes: 0,
    events: ["comment"],
    priorities: [],
    relations: [],
    projects: [],
    scope: "all",
    enabled: true,
}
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
const channels = [
    channel("inbox", "Inbox", { alwaysOn: true }),
    channel("slack", "Slack", { needsAccount: true, bundle: "item" }),
    channel("email", "Email", { leastMinutes: 15, ready: false }),
    channel("web", "Web push", { enabled: false }),
]
const answer: NotificationPreferencesAnswer = {
    events: [],
    places: (["inbox", "slack", "email", "web"] as const).map((provider) => ({
        provider,
        rules: provider === "inbox" ? [rule] : [],
        defaultRules: [rule],
        customized: false,
        reminders: provider === "email",
        reachable: provider !== "slack",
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

const saveButton = () => screen.getByRole("button", { name: "Save" })

function show() {
    vi.spyOn(inboxApi, "notificationPreferences").mockResolvedValue(answer)
    vi.spyOn(inboxApi, "channels").mockResolvedValue({ items: channels, next: "" })
    vi.spyOn(inboxApi, "liveChanges").mockResolvedValue({
        showOnBoard: true,
        sound: false,
        soundMinutes: 5,
    })
    render(
        <QueryClientProvider
            client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
        >
            <Notifications workspace="w" email="ada@example.com" />
        </QueryClientProvider>,
    )
}

describe("The notification settings", () => {
    it("show in each tab whether it tells you now, with how in its title", async () => {
        show()
        const inbox = await screen.findByRole("tab", { name: "Inbox" })
        expect(inbox.querySelector("[title]")?.getAttribute("title")).toMatch(/^right away/)
        expect(inbox.querySelector(".bg-emerald-500")).toBeTruthy()
        const quiet = screen.getByRole("tab", { name: "Quiet hours and sound" })
        expect(quiet.querySelector("[title]")?.getAttribute("title")).toBe("Quiet hours off")
        expect(quiet.querySelector(".bg-emerald-500, .bg-amber-500")).toBeNull()
        expect(screen.queryByRole("list", { name: "Where you are told now" })).toBeNull()
    })

    it("show only the channels that are on and set up in the workspace", async () => {
        show()
        await screen.findByRole("tab", { name: "Slack" })
        expect(screen.getAllByRole("tab").map((tab) => tab.textContent)).toEqual([
            "Inbox",
            "Slack",
            "Quiet hours and sound",
        ])
    })

    it("keep a tab's edits as a draft and save them together with Save", async () => {
        const saved = vi
            .spyOn(inboxApi, "setNotificationPlace")
            .mockResolvedValue(undefined as never)
        show()
        const card = await screen.findByRole("region", { name: "Rule 1" })
        expect(saveButton().hasAttribute("disabled")).toBe(true)
        expect(within(card).getByRole("button", { name: "All projects" })).toBeTruthy()
        await userEvent.click(within(card).getByRole("button", { name: "Chosen projects" }))
        await userEvent.click(within(card).getByRole("switch", { name: "Use rule 1" }))
        expect(saved).not.toHaveBeenCalled()
        expect(screen.getByText("Unsaved changes")).toBeTruthy()
        await userEvent.click(saveButton())
        await waitFor(() => expect(saved).toHaveBeenCalledTimes(1))
        expect(saved.mock.calls[0][0].body.rules[0]).toMatchObject({
            scope: "chosen",
            enabled: false,
        })
    })

    it("keep a tab's draft while another tab is open", async () => {
        show()
        await userEvent.click(await screen.findByRole("button", { name: /Add a rule/ }))
        await userEvent.click(screen.getByRole("tab", { name: "Slack" }))
        expect(await screen.findByRole("list", { name: "Get Slack messages" })).toBeTruthy()
        expect(saveButton().hasAttribute("disabled")).toBe(true)
        await userEvent.click(screen.getByRole("tab", { name: "Inbox" }))
        expect(await screen.findByRole("region", { name: "Rule 2" })).toBeTruthy()
        expect(screen.getByText("Unsaved changes")).toBeTruthy()
    })

    it("say under Save why a tab could not be saved, and keep its draft", async () => {
        vi.spyOn(inboxApi, "setNotificationPlace").mockRejectedValue(Error("Too many rules."))
        show()
        await userEvent.click(await screen.findByRole("button", { name: /Add a rule/ }))
        await userEvent.click(saveButton())
        expect((await screen.findByRole("alert")).textContent).toBe("Too many rules.")
        expect(screen.getByRole("region", { name: "Rule 2" })).toBeTruthy()
    })

    it("save only the quiet hours when only they changed", async () => {
        const quiet = vi.spyOn(inboxApi, "setQuietHours").mockResolvedValue(undefined as never)
        const live = vi.spyOn(inboxApi, "setLiveChanges").mockResolvedValue(undefined as never)
        show()
        await userEvent.click(await screen.findByRole("tab", { name: "Quiet hours and sound" }))
        await userEvent.click(
            await screen.findByRole("checkbox", { name: /Hold notifications during quiet hours/ }),
        )
        expect(quiet).not.toHaveBeenCalled()
        await userEvent.click(saveButton())
        await waitFor(() => expect(quiet).toHaveBeenCalledTimes(1))
        expect(quiet.mock.calls[0][0].body).toMatchObject({ enabled: true, start: "22:00" })
        expect(live).not.toHaveBeenCalled()
    })

    it("offer the digests of a channel, with a weekday and a time for a weekly one", async () => {
        const saved = vi
            .spyOn(inboxApi, "setNotificationPlace")
            .mockResolvedValue(undefined as never)
        channels[0] = channel("inbox", "Inbox", {
            alwaysOn: true,
            digests: ["every_day", "every_week"],
        })
        show()
        const card = await screen.findByRole("region", { name: "Rule 1" })
        await userEvent.click(within(card).getByRole("combobox", { name: "When rule 1 sends" }))
        expect(screen.queryByRole("option", { name: "Every month", hidden: true })).toBeNull()
        await userEvent.click(
            await screen.findByRole("option", { name: "Every week", hidden: true }),
        )
        expect(within(card).getByRole("combobox", { name: "Weekday" })).toBeTruthy()
        expect(within(card).getByLabelText("Time of day")).toHaveProperty("value", "08:00")
        await userEvent.click(saveButton())
        await waitFor(() => expect(saved).toHaveBeenCalled())
        expect(saved.mock.calls[0][0].body.rules[0]).toMatchObject({
            schedule: "every_week",
            day: 1,
            at: "08:00",
        })
        expect(saved.mock.calls[0][0].body.rules[0].minutes).toBeUndefined()
        channels[0] = channel("inbox", "Inbox", { alwaysOn: true })
    })

    it("keep the inbox on for reminders, and offer the switch only where messages can arrive", async () => {
        show()
        const inbox = await screen.findByRole("switch", { name: /Default reminder channel/ })
        expect(inbox.getAttribute("aria-checked")).toBe("true")
        expect(inbox.hasAttribute("disabled")).toBe(true)
        await userEvent.click(screen.getByRole("tab", { name: "Slack" }))
        await screen.findByRole("list", { name: "Get Slack messages" })
        expect(screen.queryByRole("switch", { name: /Default reminder channel/ })).toBeNull()
    })

    it("show a rule with its actions as icons and its filters folded away", async () => {
        show()
        const card = await screen.findByRole("region", { name: "Rule 1" })
        expect(within(card).getByRole("button", { name: "Remove rule" })).toBeTruthy()
        const filters = within(card).getByRole("button", { name: "Filters: none" })
        expect(filters.getAttribute("aria-expanded")).toBe("false")
    })

    it("saves a new rule with Save", async () => {
        const saved = vi
            .spyOn(inboxApi, "setNotificationPlace")
            .mockResolvedValue(undefined as never)
        show()
        await userEvent.click(await screen.findByRole("button", { name: /Add a rule/ }))
        await userEvent.click(saveButton())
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
