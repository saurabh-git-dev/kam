import { fireEvent, render, screen, waitFor, within } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { describe, expect, it, vi } from "vitest"
import { ItemPicker } from "./ItemPicker"
import { ParentDialog } from "./ParentDialog"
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
            <ParentDialog
                id="p"
                items={items}
                projectKey="ATL"
                canEdit
                busy={false}
                parentLink="WEB-4"
                stateOf={() => undefined}
                save={save}
            />,
        )
        fireEvent.click(screen.getByRole("button", { name: "Change parent" }))
        expect(option(/Near/)).toBeTruthy()
        expect(screen.queryByRole("option", { name: /Far/, hidden: true })).toBeNull()
        expect(option(/Old parent/).getAttribute("aria-selected")).toBe("true")
        fireEvent.click(screen.getByRole("button", { name: "Remove parent", hidden: true }))
        expect(save.mock.calls[0][0]).toBe("")
    })
})

describe("The Set parent dialog", () => {
    const items = [
        { id: "p", parentId: "a", archivedAt: null, title: "This one", number: 1 },
        { id: "a", parentId: null, archivedAt: null, title: "Alpha", number: 2 },
        { id: "b", parentId: null, archivedAt: null, title: "Beta", number: 3 },
        { id: "kid", parentId: "p", archivedAt: null, title: "Kid", number: 4 },
        { id: "grandkid", parentId: "kid", archivedAt: null, title: "Grandkid", number: 5 },
        { id: "gone", parentId: null, archivedAt: "2026-01-01", title: "Gone", number: 6 },
    ]
    type Save = (id: string, done: () => void, fail: (message: string) => void) => void

    const open = (save: Save, list = items) => {
        render(
            <ParentDialog
                id="p"
                items={list}
                projectKey="ATL"
                canEdit
                busy={false}
                parentLink={null}
                stateOf={() => undefined}
                save={save}
            />,
        )
        fireEvent.click(
            screen.getByRole("button", { name: list[0].parentId ? "Change parent" : "Set parent" }),
        )
        const dialog = within(screen.getByRole("dialog", { hidden: true }))
        return dialog.getByRole("button", { name: "Set parent", hidden: true }) as HTMLButtonElement
    }

    it("offers neither the item nor what is under it, nor an archived one", () => {
        open(vi.fn())
        const shown = screen.getAllByRole("option", { hidden: true }).map((one) => one.textContent)
        expect(shown).toEqual(["ATL-2Alpha", "ATL-3Beta"])
    })

    it("sets another parent once it is chosen, and closes", async () => {
        const save = vi.fn<Save>((_id, done) => done())
        const set = open(save)
        expect(set.disabled).toBe(true)
        fireEvent.click(option(/Beta/))
        expect(set.disabled).toBe(false)
        fireEvent.click(set)
        expect(save.mock.calls[0][0]).toBe("b")
        await waitFor(() => expect(screen.queryByRole("listbox", { hidden: true })).toBeNull())
    })

    it("moves with the arrows and sets with Enter", () => {
        const save = vi.fn<Save>()
        open(save)
        const search = screen.getByRole("searchbox", { name: "Find items", hidden: true })
        fireEvent.keyDown(search, { key: "ArrowDown" })
        expect(option(/Beta/).getAttribute("aria-selected")).toBe("true")
        fireEvent.keyDown(search, { key: "Enter" })
        expect(save.mock.calls[0][0]).toBe("b")
    })

    it("shows why it was refused, and stays open", async () => {
        const set = open((_id, _done, fail) =>
            fail("Choose a parent outside this item’s sub-items."),
        )
        fireEvent.click(option(/Beta/))
        fireEvent.click(set)
        expect(
            await screen.findByText("Choose a parent outside this item’s sub-items."),
        ).toBeTruthy()
        expect(screen.getByRole("listbox", { hidden: true })).toBeTruthy()
    })

    it("offers no Remove parent when there is none", () => {
        open(vi.fn(), [{ ...items[0], parentId: null }, ...items.slice(1)])
        expect(screen.queryByRole("button", { name: "Remove parent", hidden: true })).toBeNull()
    })
})
