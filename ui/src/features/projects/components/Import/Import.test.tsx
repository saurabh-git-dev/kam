import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { fireEvent, render, screen, waitFor } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { afterEach, describe, expect, it, vi } from "vitest"
import { pilotApi } from "../../../../shared/api/hooks/pilot"
import { projectsApi } from "../../../../shared/api/hooks/projects"
import { ProjectImport } from "."

const preview = {
    statuses: [{ name: "In QA", kind: "", count: 3, state: "todo", guessed: true }],
    people: [
        { name: "Ada", items: 2, comments: 0, member: null },
        { name: "Sam Lee", items: 1, comments: 0, member: "sam" },
    ],
    table: null,
    read: { columns: {}, dayFirst: null },
    items: [
        {
            key: "WEB-1",
            title: "Build the home page",
            description: "",
            status: "In QA",
            priority: "high",
            labels: ["design"],
            people: ["Ada"],
            startDate: "",
            dueDate: "2026-02-20",
            module: "",
            cycle: "",
            comments: 1,
        },
    ],
    new: 2,
    known: 1,
    labels: ["design"],
    modules: [],
    cycles: [],
}

const run = {
    id: "r1",
    source: "jira",
    label: "Jira",
    phase: "done",
    found: 3,
    done: 3,
    created: 2,
    updated: 1,
    preview,
    mapping: null,
    skipped: [],
    error: "",
    stopAsked: false,
    startedAt: "2026-01-02T10:00:00Z",
    finishedAt: "2026-01-02T10:01:00Z",
    startedBy: "Grace",
    inputs: { site: "acme.atlassian.net", project: "WEB" },
}

const table = {
    rows: 3,
    datesOpen: true,
    columns: [
        { name: "Aufgabe", field: "", samples: ["Planen"], frequent: [] },
        { name: "Stand", field: "status", samples: ["Offen"], frequent: [] },
    ],
}

function show(runs: object[], pilot = false) {
    vi.spyOn(projectsApi, "listImports").mockResolvedValue({
        runs,
        states: [
            { id: "todo", name: "Todo", stateGroup: "unstarted", aliases: [] },
            { id: "done", name: "Done", stateGroup: "completed", aliases: [] },
        ],
        members: [
            { id: "ada", name: "Ada Byron" },
            { id: "sam", name: "Sam Lee" },
        ],
        canImport: true,
    } as never)
    vi.spyOn(pilotApi, "status").mockResolvedValue({
        enabled: pilot,
        projects: [{ key: "ATL", mode: "propose" }],
    } as never)
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
    render(
        <QueryClientProvider client={client}>
            <ProjectImport workspace="kam" projectKey="ATL" />
        </QueryClientProvider>,
    )
}

const pick = async (picker: string, option: string) => {
    fireEvent.click(await screen.findByRole("button", { name: picker, hidden: true }))
    const name = (text: string) => text.startsWith(option)
    fireEvent.click(await screen.findByRole("option", { name, hidden: true }))
}

afterEach(() => vi.restoreAllMocks())

describe("Importing into a project", () => {
    it("shows the last import first, then starts from its tracker with what was typed", async () => {
        show([run])
        expect(await screen.findByText(/From Jira: 2 items added, 1 updated./)).toBeTruthy()
        expect(screen.getByText("Ada")).toBeTruthy()
        expect(screen.getByRole("radio", { name: "Jira" })).toHaveProperty("checked", true)
        expect(screen.getByRole("textbox", { name: "Jira site" })).toHaveProperty(
            "value",
            "acme.atlassian.net",
        )
        expect(screen.getByLabelText(/^API token/)).toHaveProperty("value", "")
    })

    it("asks only for the fields of the chosen tracker", async () => {
        show([])
        await userEvent.click(await screen.findByRole("radio", { name: "GitHub Issues" }))
        expect(screen.getByRole("textbox", { name: "Repository" })).toBeTruthy()
        expect(screen.queryByRole("textbox", { name: "Team key" })).toBeNull()
    })

    it("starts from a file after an import of a file", async () => {
        show([{ ...run, source: "trello", inputs: {} }])
        expect(await screen.findByLabelText("File")).toBeTruthy()
    })

    it("imports with the statuses and people that were chosen", async () => {
        const confirm = vi.spyOn(projectsApi, "confirmImport").mockResolvedValue(undefined as never)
        show([{ ...run, phase: "mapping" }])
        expect(await screen.findByText(/2 new. 1 came with an earlier import/)).toBeTruthy()
        expect(screen.queryByRole("button", { name: "Match with Pilot" })).toBeNull()
        await pick("Status for In QA", "Done")
        await pick("Who is Ada", "Ada Byron")
        expect(screen.getByRole("region", { name: "First items" }).textContent).toContain(
            "Ada Byron",
        )
        fireEvent.click(screen.getByRole("button", { name: "Import 3 items" }))
        await waitFor(() => expect(confirm).toHaveBeenCalled())
        expect(confirm.mock.calls[0][0]).toMatchObject({
            id: "r1",
            body: { statuses: { "In QA": "done" }, people: { Ada: "ada" } },
        })
    })

    it("fills in what Pilot matched only after a press, and keeps what was chosen", async () => {
        const suggest = vi.spyOn(projectsApi, "suggestMatches").mockResolvedValue({
            columns: {},
            statuses: { "In QA": "todo" },
            people: { Ada: "ada" },
            dayFirst: true,
        })
        const save = vi.spyOn(projectsApi, "saveChoices")
        show([{ ...run, phase: "mapping" }], true)
        await pick("Status for In QA", "Done")
        expect(suggest).not.toHaveBeenCalled()
        fireEvent.click(await screen.findByRole("button", { name: "Match with Pilot" }))
        await waitFor(() =>
            expect(screen.getByRole("button", { name: "Who is Ada" }).textContent).toContain(
                "Ada Byron",
            ),
        )
        expect(screen.getByRole("button", { name: "Status for In QA" }).textContent).toBe("Done")
        expect(screen.getAllByText("Pilot")).toHaveLength(1)
        expect(save).not.toHaveBeenCalled()
    })

    it("waits for a title column and the order of the dates, and reads the file again", async () => {
        const save = vi.spyOn(projectsApi, "saveChoices").mockResolvedValue(undefined as never)
        const read = { columns: { status: "Stand" }, dayFirst: null }
        show([
            {
                ...run,
                phase: "mapping",
                found: 0,
                preview: { ...preview, table, read, items: [], statuses: [], people: [] },
            },
        ])
        expect(await screen.findByText("Choose the column with the title first.")).toBeTruthy()
        expect(screen.queryByRole("button", { name: /^Import/ })).toBeNull()
        await pick("Column for Title", "Aufgabe")
        fireEvent.click(screen.getByRole("radio", { name: "3 April (day first)" }))
        await waitFor(() => expect(save).toHaveBeenCalledTimes(2))
        expect(save.mock.calls[1][0].body).toMatchObject({
            columns: { title: "Aufgabe", status: "Stand" },
            dayFirst: true,
        })
        expect(screen.getByText(/Reading the file again/)).toBeTruthy()
    })
})
