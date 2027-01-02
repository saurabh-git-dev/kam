import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { render, screen, waitFor } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { afterEach, describe, expect, it, vi } from "vitest"
import { featureKeys } from "../../../shared/api/hooks/features"
import { pilotKeys } from "../../../shared/api/hooks/pilotKeys"
import { projectKeys, projectsApi } from "../../../shared/api/hooks/projects"
import { Refused } from "../../../shared/lib/request"
import type { Project } from "../useProjects"
import { ProjectForm } from "./ProjectForm"

const project = (key: string, name: string, more: Partial<Project> = {}): Project => ({
    id: key,
    key,
    name,
    description: "",
    archivedAt: null,
    canArchive: true,
    featuresOff: [],
    ...more,
})

function show(projects: Project[], pilotManaged: string[] = []) {
    const client = new QueryClient({
        defaultOptions: { queries: { retry: false, staleTime: Infinity } },
    })
    client.setQueryData(projectKeys.workspace("acme"), projects)
    client.setQueryData(featureKeys.presets, { presets: [] })
    client.setQueryData(pilotKeys.status("acme"), {
        projects: projects.map(({ key }) => ({ key, canManage: pilotManaged.includes(key) })),
    })
    vi.spyOn(projectsApi, "listProjects").mockResolvedValue({ items: projects } as never)
    const create = vi.spyOn(projectsApi, "createProject").mockResolvedValue({} as never)
    const onDone = vi.fn()
    render(
        <QueryClientProvider client={client}>
            <ProjectForm workspace="acme" onDone={onDone}>
                {(saving) => (
                    <button type="submit" disabled={saving}>
                        Create project
                    </button>
                )}
            </ProjectForm>
        </QueryClientProvider>,
    )
    return { create, onDone }
}

const picker = () => screen.queryByRole("button", { name: "Copy settings from" })

const ticked = (name: string) => screen.getByLabelText(name).getAttribute("aria-checked") === "true"

async function chooseSource(option: string) {
    await userEvent.click(picker()!)
    const name = (text: string) => text.startsWith(option)
    await userEvent.click(await screen.findByRole("option", { name, hidden: true }))
}

async function save() {
    await userEvent.type(screen.getByLabelText("Project name"), "New work")
    await userEvent.type(screen.getByLabelText("Project key"), "NEW")
    await userEvent.click(screen.getByRole("button", { name: "Create project" }))
}

afterEach(() => vi.restoreAllMocks())

describe("The New project form", () => {
    it("has no picker for someone who manages no project", async () => {
        const { create, onDone } = show([project("ATL", "Atlas", { canArchive: false })])
        expect(picker()).toBeNull()
        await save()
        expect(create).toHaveBeenCalledWith({ body: { key: "NEW", name: "New work" } })
        await waitFor(() => expect(onDone).toHaveBeenCalled())
    })

    it("sends no source until one is chosen", async () => {
        const { create } = show([project("ATL", "Atlas")])
        expect(screen.queryByRole("button", { name: "What to copy" })).toBeNull()
        await save()
        expect(create).toHaveBeenCalledWith({ body: { key: "NEW", name: "New work" } })
    })

    it("offers only managed projects, and copies everything ticked except the members", async () => {
        const { create } = show(
            [
                project("ATL", "Atlas"),
                project("OLD", "Old work", { archivedAt: "2026-01-01T00:00:00Z" }),
                project("OPS", "Operations", { canArchive: false }),
            ],
            ["ATL"],
        )
        await userEvent.click(picker()!)
        expect(
            await screen.findByRole("option", { name: /^Old workOLD · Archived/, hidden: true }),
        ).toBeTruthy()
        expect(screen.queryByRole("option", { name: /^Operations/, hidden: true })).toBeNull()
        await userEvent.click(screen.getByRole("option", { name: /^Atlas/, hidden: true }))

        await userEvent.click(screen.getByRole("button", { name: "What to copy" }))
        expect(ticked("Members")).toBe(false)
        expect(ticked("Pilot access")).toBe(true)
        await userEvent.click(screen.getByLabelText("Templates"))
        await save()
        expect(create).toHaveBeenCalledWith({
            body: {
                key: "NEW",
                name: "New work",
                copyFrom: "ATL",
                parts: ["statuses", "labels", "fields", "blockedRule", "pilot"],
            },
        })
    })

    it("leaves Pilot access out where the person can't manage it", async () => {
        const { create } = show([project("ATL", "Atlas")])
        await chooseSource("Atlas")
        await userEvent.click(screen.getByRole("button", { name: "What to copy" }))
        expect(screen.queryByLabelText("Pilot access")).toBeNull()
        await userEvent.click(screen.getByLabelText("Members"))
        await save()
        expect(create).toHaveBeenCalledWith({
            body: {
                key: "NEW",
                name: "New work",
                copyFrom: "ATL",
                parts: ["statuses", "labels", "fields", "templates", "blockedRule", "members"],
            },
        })
    })

    it("copies nothing when every part is unticked", async () => {
        const { create } = show([project("ATL", "Atlas")])
        await chooseSource("Atlas")
        await userEvent.click(screen.getByRole("button", { name: "What to copy" }))
        for (const box of screen.getAllByRole("checkbox"))
            if (box.getAttribute("aria-checked") === "true") await userEvent.click(box)
        await save()
        expect(create).toHaveBeenCalledWith({ body: { key: "NEW", name: "New work" } })
    })

    it("shows why kam refused and keeps what was chosen", async () => {
        const { create, onDone } = show([project("ATL", "Atlas")])
        create.mockRejectedValue(new Refused(403, "You can't manage the members of that project."))
        await chooseSource("Atlas")
        await save()
        expect((await screen.findByRole("alert")).textContent).toBe(
            "You can't manage the members of that project.",
        )
        expect(picker()!.textContent).toContain("Atlas")
        expect(onDone).not.toHaveBeenCalled()
    })
})
