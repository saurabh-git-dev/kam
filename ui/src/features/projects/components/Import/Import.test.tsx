import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { render, screen } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { afterEach, describe, expect, it, vi } from "vitest"
import { projectsApi } from "../../../../shared/api/hooks/projects"
import { ProjectImport } from "."

const run = {
    id: "r1",
    source: "jira",
    label: "Jira",
    phase: "done",
    found: 3,
    done: 3,
    created: 2,
    updated: 1,
    statuses: [],
    peopleMissing: ["ada@example.com"],
    skipped: [],
    columns: null,
    error: "",
    stopAsked: false,
    startedAt: "2026-01-02T10:00:00Z",
    finishedAt: "2026-01-02T10:01:00Z",
    startedBy: "Grace",
    inputs: { site: "acme.atlassian.net", project: "WEB" },
}

function show(runs: object[]) {
    vi.spyOn(projectsApi, "listImports").mockResolvedValue({
        runs,
        states: [{ id: "todo", name: "Todo", stateGroup: "unstarted" }],
        canImport: true,
    } as never)
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
    render(
        <QueryClientProvider client={client}>
            <ProjectImport projectKey="ATL" />
        </QueryClientProvider>,
    )
}

afterEach(() => vi.restoreAllMocks())

describe("Importing into a project", () => {
    it("shows the last import first, then starts from its tracker with what was typed", async () => {
        show([run])
        expect(await screen.findByText(/From Jira: 2 items added, 1 updated./)).toBeTruthy()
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

    it("asks which status each found status gets before importing", async () => {
        const confirm = vi.spyOn(projectsApi, "confirmImport").mockResolvedValue(undefined as never)
        show([
            {
                ...run,
                phase: "mapping",
                statuses: [{ name: "In QA", kind: "", count: 3, state: "todo" }],
            },
        ])
        await userEvent.click(await screen.findByRole("button", { name: "Import 3 items" }))
        expect(confirm.mock.calls[0][0]).toMatchObject({
            id: "r1",
            body: { mapping: { "In QA": "todo" } },
        })
    })
})
