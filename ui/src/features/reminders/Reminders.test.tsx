import type { Reminder } from "@kam/api"
import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import {
    createMemoryHistory,
    createRootRoute,
    createRouter,
    RouterProvider,
} from "@tanstack/react-router"
import { fireEvent, render, screen, waitFor } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import type { ReactNode } from "react"
import { afterEach, describe, expect, it, vi } from "vitest"
import { authKeys } from "../../shared/api/hooks/auth"
import { inboxApi } from "../../shared/api/hooks/inbox"
import { setShow } from "../../shared/lib/confirm"
import { remindersApi } from "../../shared/api/hooks/reminders"
import { InboxFeed } from "../inbox/components/InboxFeed"
import { meOf } from "../settings/testing"
import { Reminders } from "./Reminders"

vi.mock("../inbox/RootNotices", () => ({ RootNotices: () => null }))

const reminder = (change: Partial<Reminder> = {}): Reminder => ({
    id: "r1",
    kind: "note",
    title: "Stand-up notes",
    body: "Write them down",
    projects: [],
    schedule: { kind: "week", days: [1, 2, 3, 4, 5], at: "09:00" },
    scheduleWords: "Weekdays at 09:00",
    timeZone: "",
    zone: "Europe/Berlin",
    endsOn: "",
    channels: [],
    paused: false,
    nextAt: new Date(Date.now() + 3600_000).toISOString(),
    sessionId: null,
    createdAt: new Date().toISOString(),
    deletedAt: null,
    lastAt: null,
    lastStatus: "",
    lastReason: "",
    lastCost: 0,
    item: "",
    places: {},
    ...change,
})

function show(page: ReactNode) {
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
    client.setQueryData(authKeys.me(), meOf(["reminders.read", "reminders.write"]))
    const router = createRouter({
        routeTree: createRootRoute({ component: () => page }),
        history: createMemoryHistory(),
    })
    render(
        <QueryClientProvider client={client}>
            <RouterProvider router={router} />
        </QueryClientProvider>,
    )
}

function lists(active: Reminder[], deleted: Reminder[] = []) {
    return vi.spyOn(remindersApi, "listReminders").mockImplementation(async (query) => ({
        items: query?.removed ? deleted : active,
        next: "",
    }))
}

afterEach(() => {
    vi.restoreAllMocks()
    setShow(undefined)
})

describe("The Reminders page", () => {
    it("shows each reminder with its schedule, and the deleted ones with Restore", async () => {
        lists(
            [
                reminder(),
                reminder({ id: "r3", title: "Sprint", nextAt: null, endsOn: "2026-01-31" }),
            ],
            [reminder({ id: "r2", title: "Old one", deletedAt: new Date().toISOString() })],
        )
        const restore = vi.spyOn(remindersApi, "restoreReminder").mockResolvedValue(reminder())
        show(<Reminders workspace="acme" />)
        expect(await screen.findByText("Stand-up notes")).toBeTruthy()
        expect(screen.getByText(/Weekdays at 09:00 · Next/)).toBeTruthy()
        expect(screen.getByText(/Weekdays at 09:00 · Ended on/)).toBeTruthy()
        await userEvent.click(screen.getAllByRole("button", { name: "Duplicate" })[0])
        expect(screen.getByText("New reminder", { selector: "h2" })).toBeTruthy()
        expect((screen.getByLabelText("Title") as HTMLInputElement).value).toBe("Stand-up notes")
        fireEvent.click(screen.getByRole("button", { name: "Close", hidden: true }))
        await userEvent.click(screen.getByRole("button", { name: "Deleted" }))
        expect(await screen.findByText(/gone for good on/)).toBeTruthy()
        await userEvent.click(screen.getByRole("button", { name: "Restore" }))
        await waitFor(() => expect(restore).toHaveBeenCalledWith({ reminder: "r2" }))
    })

    it("shows where a reminder posts and can send it to the person directly", async () => {
        lists([
            reminder({
                item: "TST-3",
                places: {
                    slack: { name: "#general · thread", thread: true, onlyMe: true, fades: true },
                },
            }),
        ])
        setShow((_, go) => go())
        const change = vi.spyOn(remindersApi, "changeReminder").mockResolvedValue(reminder())
        show(<Reminders workspace="acme" />)
        expect(await screen.findByText("About TST-3")).toBeTruthy()
        expect(screen.getByText("📍 #general · thread · only you")).toBeTruthy()
        await userEvent.click(screen.getByRole("button", { name: "Send it to me directly" }))
        await waitFor(() =>
            expect(change).toHaveBeenCalledWith({ reminder: "r1", body: { onlyMe: true } }),
        )
    })

    it("edits a posted reminder with its place in place of the defaults", async () => {
        lists([
            reminder({
                places: { slack: { name: "#all-test", thread: false, onlyMe: true, fades: true } },
            }),
        ])
        vi.spyOn(remindersApi, "previewReminder").mockResolvedValue({
            words: "Weekdays at 09:00",
            zone: "UTC",
            next: [new Date().toISOString()],
        })
        vi.spyOn(remindersApi, "reminderChannels").mockResolvedValue({
            items: [{ key: "slack", name: "Slack", byDefault: true }],
            next: "",
        } as never)
        const change = vi.spyOn(remindersApi, "changeReminder").mockResolvedValue(reminder())
        show(<Reminders workspace="acme" />)
        await userEvent.click(await screen.findByRole("button", { name: "Edit" }))
        fireEvent.click(screen.getByRole("button", { name: "Next", hidden: true }))
        expect(await screen.findByText("Weekdays at 09:00")).toBeTruthy()
        await waitFor(() =>
            expect(screen.getByRole("button", { name: "Next", hidden: true })).toHaveProperty(
                "disabled",
                false,
            ),
        )
        fireEvent.click(screen.getByRole("button", { name: "Next", hidden: true }))
        const place = await screen.findByRole("button", {
            name: "Slack · #all-test · only you",
            hidden: true,
        })
        expect(screen.queryByRole("button", { name: "My defaults", hidden: true })).toBeNull()
        expect(screen.getByText(/shows in #all-test, visible only to you/)).toBeTruthy()
        fireEvent.click(place)
        expect(screen.getByText(/It stops posting in #all-test when you save/)).toBeTruthy()
        fireEvent.click(screen.getByRole("button", { name: "Save changes", hidden: true }))
        await waitFor(() =>
            expect(change).toHaveBeenCalledWith({
                reminder: "r1",
                body: expect.objectContaining({ onlyMe: true, channels: [] }),
            }),
        )
    })

    it("starts empty with templates, and a template fills the dialog", async () => {
        lists([])
        show(<Reminders workspace="acme" />)
        await userEvent.click(await screen.findByRole("button", { name: /Weekly report/ }))
        expect((screen.getByLabelText("Title") as HTMLInputElement).value).toBe("Weekly report")
        expect(screen.getByLabelText("What Pilot should do")).toBeTruthy()
    })

    it("makes a weekly note in three steps, going to the default channels", async () => {
        lists([])
        const preview = vi.spyOn(remindersApi, "previewReminder").mockResolvedValue({
            words: "Weekdays at 09:00",
            zone: "Europe/Berlin",
            next: [new Date().toISOString()],
        })
        vi.spyOn(remindersApi, "reminderChannels").mockResolvedValue({
            items: [
                { key: "email", name: "Email", byDefault: true, why: "" },
                {
                    key: "web",
                    name: "Web push",
                    byDefault: false,
                    why: "You have no browser set up.",
                },
            ],
            next: "",
        } as never)
        const add = vi.spyOn(remindersApi, "addReminder").mockResolvedValue(reminder())
        show(<Reminders workspace="acme" />)
        await userEvent.click(await screen.findByRole("button", { name: "New reminder" }))
        fireEvent.change(screen.getByLabelText("Title"), { target: { value: "Stand-up notes" } })
        fireEvent.change(screen.getByLabelText("Text"), { target: { value: "Write them down" } })
        fireEvent.click(screen.getByRole("button", { name: "Next", hidden: true }))
        expect(await screen.findByText("Weekdays at 09:00")).toBeTruthy()
        expect(screen.getByText(/In your time zone, Europe\/Berlin\./)).toBeTruthy()
        fireEvent.click(screen.getByRole("button", { name: "Use another", hidden: true }))
        fireEvent.change(screen.getByLabelText("Time zone"), {
            target: { value: "America/New York" },
        })
        await waitFor(() =>
            expect(preview.mock.lastCall?.[0]).toEqual({
                body: expect.objectContaining({ timeZone: "America/New_York" }),
            }),
        )
        fireEvent.click(screen.getByRole("button", { name: "Use my default", hidden: true }))
        await waitFor(() =>
            expect(screen.getByRole("button", { name: "Next", hidden: true })).toHaveProperty(
                "disabled",
                false,
            ),
        )
        fireEvent.click(screen.getByRole("button", { name: "Next", hidden: true }))
        expect(await screen.findByText(/and Email, your default reminder channels/)).toBeTruthy()
        // A channel that can't reach the person is greyed out, with why.
        expect(screen.getByRole("button", { name: "Web push", hidden: true })).toHaveProperty(
            "disabled",
            true,
        )
        expect(screen.getByText("You have no browser set up.")).toBeTruthy()
        fireEvent.click(screen.getByRole("button", { name: "Create reminder", hidden: true }))
        await waitFor(() =>
            expect(add).toHaveBeenCalledWith({
                body: expect.objectContaining({
                    kind: "note",
                    title: "Stand-up notes",
                    schedule: { kind: "week", at: "09:00", days: [1, 2, 3, 4, 5] },
                    channels: [],
                    timeZone: "",
                }),
            }),
        )
    })
})

describe("A reminder in the inbox", () => {
    it("shows its text and can be snoozed", async () => {
        vi.spyOn(inboxApi, "unread").mockResolvedValue({ unread: 1 } as never)
        vi.spyOn(inboxApi, "entries").mockResolvedValue({
            items: [
                {
                    id: 12,
                    kind: "reminder",
                    at: new Date().toISOString(),
                    seen: false,
                    title: "Overdue work",
                    text: "",
                    link: "/reminders",
                    project: "",
                    group: "",
                    detail: {
                        runId: 7,
                        reminderId: "r1",
                        kind: "pilot",
                        status: "sent",
                        reason: "",
                        body: "Two items are overdue.",
                        sessionId: "c1",
                        messageId: 3,
                    },
                },
            ],
            next: "",
        } as never)
        const snooze = vi.spyOn(remindersApi, "snoozeRun").mockResolvedValue({ until: "" } as never)
        show(<InboxFeed workspace="acme" />)
        expect(await screen.findByText("Two items are overdue.")).toBeTruthy()
        expect(screen.getByRole("link", { name: /Open chat/ }).getAttribute("href")).toContain(
            "chat=c1",
        )
        await userEvent.click(screen.getByRole("button", { name: "Snooze · Overdue work" }))
        await userEvent.click(
            await screen.findByRole("menuitem", { name: "In 1 hour", hidden: true }),
        )
        await waitFor(() => expect(snooze).toHaveBeenCalledWith({ run: "7", body: { _for: "1h" } }))
    })
})
