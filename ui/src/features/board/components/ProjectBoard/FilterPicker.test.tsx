import { fireEvent, render, screen } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { describe, expect, it, vi } from "vitest"
import { labelOption } from "../../../items/ItemPickers"
import { FilterPicker, listChoices } from "./FilterPicker"

const labels = [
    { id: "bug", name: "Bug", color: "#f00", icon: "bug" },
    { id: "docs", name: "Docs", color: "#00f", icon: "book" },
]

describe("A filter of the Filter menu", () => {
    it("finds a label by its search and shows each with its icon", async () => {
        const change = vi.fn()
        render(
            <FilterPicker
                name="label"
                title="Label"
                multiple
                chosen={[]}
                search="Find labels"
                choices={listChoices(
                    "All labels",
                    "",
                    labels.map((l) => labelOption(l, false)),
                )}
                change={change}
            />,
        )
        await userEvent.click(screen.getByRole("button", { name: "Label" }))
        fireEvent.change(screen.getByRole("searchbox", { name: "Find labels", hidden: true }), {
            target: { value: "bu" },
        })
        expect(screen.queryByRole("button", { name: "Docs", hidden: true })).toBeNull()
        const bug = screen.getByRole("button", { name: "Bug", hidden: true })
        expect(bug.querySelector("svg")).toBeTruthy()
        fireEvent.click(bug)
        expect(change).toHaveBeenCalledWith(["bug"])
    })

    it("shows the chosen label, and offers nobody for the assignee", async () => {
        const change = vi.fn()
        render(
            <>
                <FilterPicker
                    name="label"
                    title="Label"
                    chosen={["docs"]}
                    choices={listChoices(
                        "All labels",
                        "",
                        labels.map((l) => labelOption(l, false)),
                    )}
                    change={vi.fn()}
                />
                <FilterPicker
                    name="assignee"
                    title="Assignee"
                    chosen={[]}
                    search="Find people"
                    choices={listChoices("All assignees", "Unassigned", [
                        { id: "p1", text: "Ann" },
                    ])}
                    change={change}
                />
            </>,
        )
        expect(screen.getByRole("button", { name: "Label" }).textContent).toBe("Docs")
        await userEvent.click(screen.getByRole("button", { name: "Assignee" }))
        fireEvent.click(screen.getByRole("button", { name: "Unassigned", hidden: true }))
        expect(change).toHaveBeenCalledWith(["none"])
    })

    it("adds and takes away labels when several may be chosen, and All clears them", async () => {
        const change = vi.fn()
        render(
            <FilterPicker
                name="label"
                title="Label"
                multiple
                chosen={["bug"]}
                choices={listChoices(
                    "All labels",
                    "No label",
                    labels.map((l) => labelOption(l, false)),
                )}
                change={change}
            />,
        )
        await userEvent.click(screen.getByRole("button", { name: "Label" }))
        fireEvent.click(screen.getByRole("button", { name: "Docs", hidden: true }))
        expect(change).toHaveBeenLastCalledWith(["bug", "docs"])
        fireEvent.click(screen.getByRole("button", { name: "Bug", hidden: true }))
        expect(change).toHaveBeenLastCalledWith([])
        fireEvent.click(screen.getByRole("button", { name: "No label", hidden: true }))
        expect(change).toHaveBeenLastCalledWith(["bug", "none"])
    })
})
