import { fireEvent, render, screen } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { describe, expect, it, vi } from "vitest"
import { ItemPicker } from "./ItemPicker"
import { SubItemActions } from "./SubItemActions"

const options = [
    { id: "a", text: "Alpha", selected: false },
    { id: "b", text: "Beta", selected: true },
]

describe("A picker", () => {
    it("chooses the first match with Enter in its search", async () => {
        const choose = vi.fn()
        render(
            <ItemPicker
                title="Label"
                name="label"
                search="Find"
                options={options}
                busy={false}
                disabled={false}
                onChoose={choose}
            >
                Pick
            </ItemPicker>,
        )
        await userEvent.click(screen.getByRole("button", { name: "Label" }))
        const find = screen.getByRole("searchbox", { name: "Find", hidden: true })
        // The menu counts as hidden in jsdom, so the typing is set directly.
        fireEvent.change(find, { target: { value: "alp" } })
        fireEvent.keyDown(find, { key: "Enter" })
        expect(choose).toHaveBeenCalledWith("a")
    })

    it("does not choose again what is chosen when only one may be", async () => {
        const choose = vi.fn()
        render(
            <ItemPicker
                title="Status"
                name="state"
                options={options}
                busy={false}
                disabled={false}
                onChoose={choose}
            >
                Pick
            </ItemPicker>,
        )
        await userEvent.click(screen.getByRole("button", { name: "Status" }))
        await userEvent.click(screen.getByRole("button", { name: "Beta", hidden: true }))
        expect(choose).not.toHaveBeenCalled()
    })
})

describe("The sub-item actions", () => {
    const items = [
        { id: "p", parentId: null, archivedAt: null, title: "Parent", number: 1 },
        { id: "c", parentId: "o", archivedAt: null, title: "Child elsewhere", number: 2 },
        { id: "o", parentId: null, archivedAt: null, title: "Other", number: 3 },
    ]

    it("asks before moving an item that has another parent", async () => {
        const save = vi.fn()
        render(<SubItemActions id="p" items={items} projectKey="ATL" busy={false} save={save} />)
        await userEvent.click(screen.getByRole("button", { name: "Link existing" }))
        await userEvent.click(screen.getByRole("button", { name: /Child elsewhere/, hidden: true }))
        expect(save).not.toHaveBeenCalled()
        expect(screen.getByText("Move ATL-2 from ATL-3 to ATL-1?")).toBeTruthy()
        await userEvent.click(screen.getByRole("button", { name: "Move sub-item", hidden: true }))
        expect(save.mock.calls[0][0]).toEqual({ childId: "c" })
    })
})
