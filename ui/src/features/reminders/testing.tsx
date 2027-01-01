import type { Reminder } from "@kam/api"
import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import {
    createMemoryHistory,
    createRootRoute,
    createRouter,
    RouterProvider,
} from "@tanstack/react-router"
import { render } from "@testing-library/react"
import type { ReactNode } from "react"
import { vi } from "vitest"
import { authKeys } from "../../shared/api/hooks/auth"
import { remindersApi } from "../../shared/api/hooks/reminders"
import { meOf } from "../settings/testing"

export const reminder = (change: Partial<Reminder> = {}): Reminder => ({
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

export function show(page: ReactNode) {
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

export function lists(active: Reminder[], deleted: Reminder[] = []) {
    return vi.spyOn(remindersApi, "listReminders").mockImplementation(async (query) => ({
        items: query?.removed ? deleted : active,
        next: "",
    }))
}
