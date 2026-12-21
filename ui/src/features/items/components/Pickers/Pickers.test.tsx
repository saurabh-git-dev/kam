import { fireEvent, render, screen } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { describe, expect, it, vi } from "vitest"
import { ItemPicker } from "./ItemPicker"
import { ParentPicker } from "./ParentPicker"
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

describe("Items of another project", () => {
    const items = [
        { id: "p", parentId: "old", archivedAt: null, title: "This one", number: 1 },
        { id: "near", parentId: null, archivedAt: null, title: "Near", number: 2 },
        {
            id: "far",
            parentId: null,
            archivedAt: null,
            title: "Far",
            number: 3,
            projectKey: "WEB",
            writable: true,
        },
        {
            id: "old",
            parentId: null,
            archivedAt: null,
            title: "Old parent",
            number: 4,
            projectKey: "WEB",
            writable: true,
        },
    ]

    it("are not offered as a sub-item", async () => {
        render(<SubItemActions id="p" items={items} projectKey="ATL" busy={false} save={vi.fn()} />)
        await userEvent.click(screen.getByRole("button", { name: "Link existing" }))
        expect(screen.getByRole("button", { name: /Near/, hidden: true })).toBeTruthy()
        expect(screen.queryByRole("button", { name: /Far/, hidden: true })).toBeNull()
    })

    it("are not offered as the parent, but the old one can be taken off", async () => {
        const save = vi.fn()
        render(
            <ParentPicker
                id="p"
                items={items}
                projectKey="ATL"
                canEdit
                busy={false}
                parentLink="WEB-4"
                save={save}
            />,
        )
        await userEvent.click(screen.getByRole("button", { name: "Change parent" }))
        expect(screen.getByRole("button", { name: /Near/, hidden: true })).toBeTruthy()
        expect(screen.queryByRole("button", { name: /Far/, hidden: true })).toBeNull()
        await userEvent.click(screen.getByRole("button", { name: "Unlink parent", hidden: true }))
        expect(save.mock.calls[0][0]).toBe("")
    })
})
