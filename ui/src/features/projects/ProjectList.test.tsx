import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { fireEvent, render, screen, waitFor } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { afterEach, beforeEach, expect, it, vi } from "vitest"
import { projectKeys, projectsApi } from "../../shared/api/hooks/projects"
import type { Me } from "../../shared/lib/me"
import { ProjectList } from "./ProjectList"
import { addTopBarPlaces } from "../../shared/components/TopBarSlot.testing"

beforeEach(addTopBarPlaces)
afterEach(() => vi.restoreAllMocks())

it("makes a project in a dialog, which closes once it is saved", async () => {
    const client = new QueryClient({
        defaultOptions: { queries: { retry: false, staleTime: Infinity } },
    })
    client.setQueryData(projectKeys.workspace("acme"), [])
    vi.spyOn(projectsApi, "listProjects").mockResolvedValue({ items: [] } as never)
    const create = vi.spyOn(projectsApi, "createProject").mockResolvedValue({} as never)
    render(
        <QueryClientProvider client={client}>
            <ProjectList workspace="acme" me={{ permissions: ["projects.create"] } as Me} />
        </QueryClientProvider>,
    )
    expect(screen.queryByRole("dialog", { hidden: true })).toBeNull()
    await userEvent.click(screen.getByRole("button", { name: "New project" }))
    // jsdom takes an open dialog for hidden: it has no name there, and typing does not reach its fields.
    const dialog = await screen.findByRole("dialog", { hidden: true })
    expect(dialog.contains(screen.getByLabelText("Project name"))).toBe(true)
    fireEvent.change(screen.getByLabelText("Project name"), { target: { value: "New work" } })
    fireEvent.change(screen.getByLabelText("Project key"), { target: { value: "NEW" } })
    await userEvent.click(screen.getByRole("button", { name: "Create project", hidden: true }))
    expect(create).toHaveBeenCalledWith({ body: { key: "NEW", name: "New work" } })
    await waitFor(() => expect(screen.queryByRole("dialog", { hidden: true })).toBeNull())
})
