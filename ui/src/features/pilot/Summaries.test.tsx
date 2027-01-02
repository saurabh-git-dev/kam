import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { render, screen, within } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import type { ReactNode } from "react"
import { describe, expect, it, vi } from "vitest"
import { pilotKeys } from "../../shared/api/hooks/pilot"
import type { Item } from "../items/boardDisplay"
import { ProjectPilotAccess } from "./ProjectPilotAccess"
import { ItemNoteView, ProjectFacts, ProjectNoteView, type Work } from "./SummaryParts"

vi.mock("@tanstack/react-router", () => ({ useRouter: () => ({ history: { push: vi.fn() } }) }))

const item = (number: number, change: Partial<Item> = {}) =>
    ({
        id: "i" + number,
        number,
        title: "Item " + number,
        priority: "none",
        stateId: "todo",
        dueDate: "",
        archivedAt: null,
        assigneeIds: [],
        labelIds: [],
        ...change,
    }) as Item

const work = (items: Item[]): Work => ({
    projectKey: "ATL",
    items,
    states: [
        { id: "todo", name: "Todo", stateGroup: "unstarted" },
        { id: "doing", name: "Doing", stateGroup: "started" },
        { id: "done", name: "Done", stateGroup: "completed" },
    ],
    labels: [],
    people: [],
    openItem: vi.fn(),
})

function withClient(node: ReactNode, status?: unknown) {
    const client = new QueryClient({
        defaultOptions: { queries: { staleTime: Infinity, retry: false } },
    })
    client.setQueryData(pilotKeys.status("kam"), status)
    return render(<QueryClientProvider client={client}>{node}</QueryClientProvider>)
}

describe("A summary", () => {
    it("links only the work items that are on screen, and keeps other keys as text", () => {
        withClient(
            <ItemNoteView
                note={{ now: "Waits for ATL-2 and ATL-9.", blocking: [], next: [], decided: [] }}
                work={work([item(2)])}
            />,
        )
        expect(screen.getByRole("link", { name: /ATL-2/ }).getAttribute("href")).toBe("?item=ATL-2")
        expect(screen.queryByRole("link", { name: /ATL-9/ })).toBeNull()
        expect(screen.getByText(/and ATL-9\./)).toBeTruthy()
    })

    it("names its parts only when they have points", () => {
        withClient(
            <ItemNoteView
                note={{
                    now: "Ready.",
                    blocking: [],
                    next: [{ text: "Ship it", who: "" }],
                    decided: [],
                }}
                work={work([])}
            />,
        )
        expect(screen.getByRole("heading", { name: "Next" })).toBeTruthy()
        expect(screen.queryByRole("heading", { name: "Blocked by" })).toBeNull()
    })

    it("says from when it starts when the discussion was too long", () => {
        const note = { now: "Ready.", blocking: [], next: [], decided: [] }
        const { unmount } = withClient(<ItemNoteView note={note} work={work([])} />)
        expect(screen.queryByText(/too much to read/)).toBeNull()
        unmount()
        withClient(<ItemNoteView note={{ ...note, since: "2026-03-05" }} work={work([])} />)
        expect(screen.getByText(/leaves out the threads that started before .*5/)).toBeTruthy()
    })

    it("shows three work items of a topic, and the rest on request", async () => {
        const items = [1, 2, 3, 4, 5].map((n) => item(n))
        withClient(
            <ProjectNoteView
                note={{
                    headline: "Going well.",
                    attention: [
                        {
                            title: "Sign-in",
                            text: "",
                            items: items.map((one) => "ATL-" + one.number),
                        },
                    ],
                    progress: [],
                }}
                work={work(items)}
            />,
        )
        const topic = screen.getByRole("listitem")
        expect(within(topic).getAllByRole("link")).toHaveLength(3)
        await userEvent.click(within(topic).getByRole("button", { name: "Show 2 more" }))
        expect(within(topic).getAllByRole("link")).toHaveLength(5)
    })
})

describe("A project's facts", () => {
    it("count from the board, without archived or cancelled work", () => {
        withClient(
            <ProjectFacts
                work={work([
                    item(1, { stateId: "done" }),
                    item(2, { stateId: "doing", assigneeIds: ["p1"] }),
                    item(3),
                    item(4, { archivedAt: "2026-01-01" }),
                ])}
                blocked={(one) => one.number === 3}
            />,
        )
        expect(screen.getByText("1 of 3 done")).toBeTruthy()
        expect(screen.getByText("33%")).toBeTruthy()
        const facts = screen
            .getAllByRole("term")
            .map((term) => [
                term.textContent,
                term.nextElementSibling?.textContent ?? term.previousElementSibling?.textContent,
            ])
        expect(facts).toEqual([
            ["In progress", "1"],
            ["Blocked", "1"],
            ["Overdue", "0"],
            ["No assignee", "1"],
        ])
    })
})

const status = (canManage: boolean) => ({
    enabled: true,
    codeHosts: ["GitHub"],
    projects: [
        {
            key: "ATL",
            mode: "read",
            canManage,
            readFiles: true,
            readCode: false,
            readSource: false,
            inComments: false,
        },
    ],
})

describe("Pilot's settings of a project", () => {
    it("are only there for someone who manages the project", () => {
        withClient(<ProjectPilotAccess workspace="kam" projectKey="ATL" />, status(false))
        expect(screen.queryByLabelText("Access")).toBeNull()
    })

    it("show the access and what Pilot may also read", () => {
        withClient(<ProjectPilotAccess workspace="kam" projectKey="ATL" />, status(true))
        expect(screen.getByRole("button", { name: "Access" }).textContent).toBe("Read only")
        expect(
            screen
                .getByRole("checkbox", { name: /Attached files/ })
                .getAttribute("aria-checked") === "true",
        ).toBe(true)
        expect(screen.getByText("Linked issues and pull requests on GitHub")).toBeTruthy()
    })
})
