import { screen, waitFor, within } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { afterEach, describe, expect, it, vi } from "vitest"
import { settingsApi } from "../../../../shared/api/hooks/settings"
import { inPopup, meOf, renderSettings, rolesOf } from "../../testing"
import { Roles } from "."
import { EditRole } from "./EditRole"
import { turn } from "./permissions"

afterEach(() => vi.restoreAllMocks())

const roleOf = (id: string) => rolesOf().find((one) => one.id === id)!

describe("Roles", () => {
    it("opens with how many roles there are, then lists each kind", () => {
        renderSettings(<Roles />)
        const now = within(screen.getByLabelText("Now"))
        expect(now.getByText("Roles in kam").nextSibling?.textContent).toBe("3")
        expect(now.getByText("Made here").nextSibling?.textContent).toBe("2")
        const kam = screen.getByRole("list", { name: "Roles in kam" })
        expect(within(kam).getAllByRole("button")).toHaveLength(3)
        expect(within(kam).getAllByLabelText("Part of kam: it can’t be changed")).toHaveLength(2)
        const project = screen.getByRole("list", { name: "Roles in a project" })
        expect(within(project).getByText("3 memberships")).toBeTruthy()
    })

    it("turns on what a permission needs, and off what needs it", () => {
        expect(new Set(turn([], "wiki.manage", true))).toEqual(
            new Set(["wiki.manage", "wiki.read", "wiki.write"]),
        )
        expect(turn(["wiki.read", "wiki.write", "wiki.manage"], "wiki.read", false)).toEqual([])
    })

    it("saves a role with the permissions ticked", async () => {
        const save = vi.spyOn(settingsApi, "saveRole").mockResolvedValue(undefined as never)
        renderSettings(inPopup(<EditRole role={roleOf("admin")} onClose={vi.fn()} />))
        await userEvent.click(screen.getByRole("checkbox", { name: /Read the wiki/, hidden: true }))
        await userEvent.click(screen.getByRole("button", { name: "Save", hidden: true }))
        await waitFor(() =>
            expect(save).toHaveBeenCalledWith({
                body: {
                    name: "Admin",
                    about: "Runs kam",
                    kind: "instance",
                    id: "admin",
                    permissions: ["people.manage", "roles.manage", "wiki.read"],
                },
            }),
        )
    })

    it("shows a role that allows more than you can do, without a way to change it", () => {
        renderSettings(inPopup(<EditRole role={roleOf("admin")} onClose={vi.fn()} />), {
            me: meOf(["people.manage"]),
        })
        expect(screen.getByText(/allows things that you can’t do yourself/)).toBeTruthy()
        expect(screen.queryByRole("button", { name: "Save", hidden: true })).toBeNull()
        expect(screen.queryByRole("button", { name: "Cancel", hidden: true })).toBeNull()
    })
})
