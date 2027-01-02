import { fireEvent, render, screen, waitFor } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { describe, expect, it, vi } from "vitest"
import { ItemPicker } from "./ItemPicker"
import { ParentPicker } from "./ParentPicker"
import { LinkSubItems } from "./LinkSubItems"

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
                search
                options={options}
                busy={false}
                disabled={false}
                onChoose={choose}
            >
                Pick
            </ItemPicker>,
        )
        await userEvent.click(screen.getByRole("button", { name: "Label" }))
        const find = screen.getByRole("combobox", { name: "Label", hidden: true })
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
        await userEvent.click(screen.getByRole("option", { name: "Beta", hidden: true }))
        expect(choose).not.toHaveBeenCalled()
    })
})

const option = (name: RegExp) => screen.getByRole("option", { name, hidden: true })

describe("The sub-item actions", () => {
    const items = [
        { id: "p", parentId: null, archivedAt: null, title: "Parent", number: 1 },
        { id: "c", parentId: "o", archivedAt: null, title: "Child elsewhere", number: 2 },
        { id: "o", parentId: null, archivedAt: null, title: "Other", number: 3 },
    ]

    const open = (link = vi.fn(async (_id: string) => {})) => {
        render(
            <LinkSubItems
                id="p"
                items={items}
                projectKey="ATL"
                busy={false}
                stateOf={() => undefined}
                link={link}
            />,
        )
        fireEvent.click(screen.getByRole("button", { name: "Link existing" }))
        return link
    }

    it("links the items ticked in the dialog, each once, and says it will move one from its parent", async () => {
        const link = open()
        expect(screen.queryByRole("option", { name: /Parent/, hidden: true })).toBeNull()
        expect(option(/Child elsewhere/).textContent).toContain("Moves from its parent")
        fireEvent.click(option(/Child elsewhere/))
        fireEvent.click(option(/Other/))
        expect(screen.getByText("2 selected")).toBeTruthy()
        fireEvent.click(screen.getByRole("button", { name: "Add 2 sub-items", hidden: true }))
        await waitFor(() => expect(link.mock.calls).toEqual([["c"], ["o"]]))
    })

    it("finds by key or title, ticks with Space and adds with Enter", async () => {
        const link = open()
        const search = screen.getByRole("searchbox", { name: "Find items", hidden: true })
        fireEvent.change(search, { target: { value: "ATL-3" } })
        expect(screen.getAllByRole("option", { hidden: true })).toHaveLength(1)
        fireEvent.keyDown(search, { key: "ArrowDown" })
        const list = screen.getByRole("listbox", { hidden: true })
        fireEvent.keyDown(list, { key: " " })
        expect(option(/Other/).getAttribute("aria-selected")).toBe("true")
        fireEvent.keyDown(list, { key: "Enter" })
        await waitFor(() => expect(link).toHaveBeenCalledWith("o"))
    })

    it("keeps the items that were refused ticked, and names them", async () => {
        open(
            vi.fn(async (id: string) => {
                if (id === "c") throw new Error("Moved meanwhile")
            }),
        )
        fireEvent.click(option(/Child elsewhere/))
        fireEvent.click(option(/Other/))
        fireEvent.click(screen.getByRole("button", { name: "Add 2 sub-items", hidden: true }))
        expect(await screen.findByText("Not added. ATL-2: Moved meanwhile")).toBeTruthy()
        expect(screen.getByText("1 selected")).toBeTruthy()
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

    it("are not offered as a sub-item", () => {
        render(
            <LinkSubItems
                id="p"
                items={items}
                projectKey="ATL"
                busy={false}
                stateOf={() => undefined}
                link={vi.fn()}
            />,
        )
        fireEvent.click(screen.getByRole("button", { name: "Link existing" }))
        expect(screen.getByRole("option", { name: /Near/, hidden: true })).toBeTruthy()
        expect(screen.queryByRole("option", { name: /Far/, hidden: true })).toBeNull()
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
        expect(screen.getByRole("option", { name: /Near/, hidden: true })).toBeTruthy()
        expect(screen.queryByRole("option", { name: /Far/, hidden: true })).toBeNull()
        await userEvent.click(screen.getByRole("option", { name: "Unlink parent", hidden: true }))
        expect(save.mock.calls[0][0]).toBe("")
    })
})
