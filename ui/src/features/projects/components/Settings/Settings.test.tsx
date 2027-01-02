import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { render, screen, waitFor } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import type { ReactNode } from "react"
import { afterEach, describe, expect, it, vi } from "vitest"
import { authKeys } from "../../../../shared/api/hooks/auth"
import { projectKeys, projectsApi } from "../../../../shared/api/hooks/projects"
import { settingsKeys } from "../../../../shared/api/hooks/settings"
import type { Project } from "../../useProjects"
import { Archive } from "./Archive"
import { Export } from "./Export"
import { Members } from "./Members"

function show(node: ReactNode, permissions: string[] = []) {
    const client = new QueryClient({
        defaultOptions: { queries: { retry: false, staleTime: Infinity } },
    })
    client.setQueryData(authKeys.me(), { permissions })
    client.setQueryData(settingsKeys.of("/roles"), [
        { id: "member", name: "Member", kind: "project" },
        { id: "viewer", name: "Viewer", kind: "project" },
        { id: "bot", name: "Bot", kind: "project" },
    ])
    client.setQueryData(projectKeys.members("acme", "ATL"), {
        members: [
            {
                id: "p-ada",
                email: "ada@x.test",
                name: "Ada",
                role: "member",
                roleName: "Member",
                active: true,
                machine: false,
                bot: false,
            },
        ],
        others: [
            { id: "p-bo", email: "bo@x.test", name: "Bo", machine: false, bot: false },
            { id: "p-gh", email: "gh@bot.invalid", name: "GitHub", machine: true, bot: true },
        ],
        bots: [{ name: "Pilot", description: "Answers when mentioned." }],
    })
    return render(<QueryClientProvider client={client}>{node}</QueryClientProvider>)
}

afterEach(() => vi.restoreAllMocks())

const choose = async (picker: string, option: string) => {
    // The dialog is still opening, which jsdom takes for hidden.
    await userEvent.click(await screen.findByRole("button", { name: picker, hidden: true }))
    const name = (text: string) => text.startsWith(option)
    await userEvent.click(await screen.findByRole("option", { name, hidden: true }))
}

describe("The members of a project", () => {
    it("adds someone with a role from the Add member dialog", async () => {
        const set = vi.spyOn(projectsApi, "setMember").mockResolvedValue(undefined as never)
        show(<Members workspace="acme" projectKey="ATL" canManage />)
        await userEvent.click(screen.getByRole("button", { name: "Add member" }))
        await choose("Person", "Bo")
        await choose("Role", "Viewer")
        await userEvent.click(screen.getByRole("button", { name: "Add to project", hidden: true }))
        await waitFor(() =>
            expect(set.mock.calls[0][0]).toEqual({
                key: "ATL",
                body: { email: "bo@x.test", role: "viewer" },
            }),
        )
    })

    it("gives a bot the Bot role at first, and shows Pilot in every project", async () => {
        show(<Members workspace="acme" projectKey="ATL" canManage />)
        expect(screen.getByText("Pilot")).toBeTruthy()
        expect(screen.queryByRole("button", { name: "Remove Pilot" })).toBeNull()
        await userEvent.click(screen.getByRole("button", { name: "Add member" }))
        await choose("Person", "GitHub")
        expect(screen.getByRole("button", { name: "Role", hidden: true }).textContent).toContain(
            "Bot",
        )
    })

    it("shows only the roles to someone who doesn't manage members", () => {
        show(<Members workspace="acme" projectKey="ATL" canManage={false} />)
        expect(screen.getByText("Member")).toBeTruthy()
        expect(screen.queryByRole("button", { name: "Add member" })).toBeNull()
        expect(screen.queryByRole("button", { name: "Remove Ada" })).toBeNull()
    })
})

describe("The archive of a project", () => {
    const project = { key: "ATL", name: "kam", canArchive: true } as Project

    it("says the project is in use and offers to archive it", () => {
        show(<Archive workspace="acme" project={{ ...project, archivedAt: null } as Project} />)
        expect(screen.getByText("Active")).toBeTruthy()
        expect(screen.getByRole("button", { name: "Archive project" })).toBeTruthy()
    })

    it("keeps deleting an archived project closed away", async () => {
        show(
            <Archive
                workspace="acme"
                project={{ ...project, archivedAt: "2026-01-01T00:00:00Z" } as Project}
            />,
            ["projects.delete"],
        )
        expect(screen.getByText("Archived")).toBeTruthy()
        const closed = screen.getByRole("button", { name: "Delete" })
        expect(closed.getAttribute("aria-expanded")).toBe("false")
    })
})

describe("The export of a project", () => {
    it("leaves the files out when asked", async () => {
        show(<Export projectKey="ATL" />)
        const link = screen.getByRole("link", { name: "Download export" })
        expect(link.getAttribute("href")).toBe("/api/v1/projects/ATL/export")
        await userEvent.click(screen.getByRole("checkbox", { name: "Include the attached files" }))
        expect(link.getAttribute("href")).toBe("/api/v1/projects/ATL/export?files=false")
    })
})
