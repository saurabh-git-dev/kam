import type { MoveOptionsAnswer } from "@kam/api"
import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { render, screen, waitFor } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { afterEach, describe, expect, it, vi } from "vitest"
import { itemsApi } from "../../../../shared/api/hooks/items"
import { MoveDialog } from "./MoveDialog"

const push = vi.fn()
vi.mock("@tanstack/react-router", () => ({ useRouter: () => ({ history: { push } }) }))

// jsdom has no Popover API, so the open dialog and its pickers count as hidden to Testing Library.
const hidden = { hidden: true }
const button = (name: string | RegExp) => screen.getByRole("button", { ...hidden, name })
const find = (name: string | RegExp) => screen.findByRole("button", { ...hidden, name })
const pick = (name: string | RegExp) => screen.findByRole("option", { ...hidden, name })

const target: MoveOptionsAnswer = {
    projects: [{ key: "PCK", name: "Pilot check" }],
    states: [
        {
            id: "s1",
            name: "Backlog",
            picked: false,
            color: "#888",
            icon: "circle",
            detail: "backlog",
        },
        {
            id: "s2",
            name: "In progress",
            picked: true,
            color: "#e90",
            icon: "circle",
            detail: "started",
        },
    ],
    labels: [
        { id: "l1", name: "Bug", picked: true, color: "#e11", icon: "bug" },
        { id: "l2", name: "UI", picked: false, color: "#11e", icon: "tag" },
    ],
    people: [{ id: "p1", name: "Ada", picked: true, detail: "ada@example.test" }],
    cycles: [{ id: "c1", name: "Sprint 4", picked: false }],
    modules: [],
    dropped: ['Label "design"', 'Cycle "Sprint 1"'],
    unwatched: ["Bo"],
    subItems: 2,
    relations: 0,
}
const empty = {
    ...target,
    states: [],
    labels: [],
    people: [],
    cycles: [],
    dropped: [],
    unwatched: [],
    subItems: 0,
    relations: 0,
}

function show() {
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
    render(
        <QueryClientProvider client={client}>
            <MoveDialog url="/api/v1/projects/ATL/items/i1" itemKey="ATL-12" close={vi.fn()} />
        </QueryClientProvider>,
    )
}

async function choosePCK() {
    await waitFor(() => expect(button("Project").hasAttribute("disabled")).toBe(false))
    await userEvent.click(button("Project"))
    await userEvent.click(await pick(/^Pilot check/))
}

afterEach(() => {
    vi.restoreAllMocks()
    push.mockClear()
})

describe("Moving an item to another project", () => {
    it("prefills what fits the target with the open item's pickers, and moves with the choices", async () => {
        const options = vi
            .spyOn(itemsApi, "moveOptions")
            .mockImplementation(async ({ to }) => (to ? target : empty))
        const move = vi.spyOn(itemsApi, "moveToProject").mockResolvedValue({
            key: "PCK-31",
            project: "PCK",
            subItems: ["PCK-32", "PCK-33"],
            unwatched: ["Bo"],
        })
        show()
        expect(button("Move")).toHaveProperty("disabled", true)
        await choosePCK()
        await waitFor(() =>
            expect(options).toHaveBeenCalledWith(
                { key: "ATL", item: "i1", to: "PCK" },
                expect.anything(),
            ),
        )
        expect((await find("Status")).textContent).toContain("In progress")
        expect(button("Labels").textContent).toContain("Bug")
        expect(button("Assignees").textContent).not.toContain("Unassigned")
        expect(screen.queryByText("Skip relations")).toBeNull()
        expect(screen.getByText(/left behind: Label "design", Cycle "Sprint 1"/)).toBeTruthy()
        expect(screen.getByText(/stop following it: Bo/)).toBeTruthy()

        await userEvent.click(button("Labels"))
        await userEvent.click(await pick("UI"))
        await userEvent.click(button("Assignees"))
        await userEvent.click(await pick(/^Ada/))
        await userEvent.click(button("Cycle"))
        await userEvent.click(await pick("Sprint 4"))
        await userEvent.click(
            screen.getByRole("switch", { ...hidden, name: /Leave its 2 sub-items/ }),
        )
        await userEvent.click(button("Move"))
        await waitFor(() =>
            expect(move).toHaveBeenCalledWith({
                key: "ATL",
                item: "i1",
                body: {
                    project: "PCK",
                    stateId: "s2",
                    labelIds: ["l1", "l2"],
                    assigneeIds: [],
                    cycleId: "c1",
                    moduleId: undefined,
                    skipRelations: false,
                    leaveSubItems: true,
                },
            }),
        )
        await waitFor(() => expect(push).toHaveBeenCalledWith("/projects/PCK?item=PCK-31"))
    })

    it("offers to skip relations only when there are some, and shows why kam refused", async () => {
        vi.spyOn(itemsApi, "moveOptions").mockResolvedValue({
            ...target,
            relations: 3,
            subItems: 0,
        })
        vi.spyOn(itemsApi, "moveToProject").mockRejectedValue(new Error("Pick a status of PCK."))
        show()
        await choosePCK()
        expect(await screen.findByText("Skip relations")).toBeTruthy()
        expect(screen.queryByText(/sub-item/)).toBeNull()
        await userEvent.click(button("Move"))
        expect((await screen.findByRole("alert", hidden)).textContent).toBe("Pick a status of PCK.")
        expect(push).not.toHaveBeenCalled()
    })
})
