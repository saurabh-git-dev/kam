import type { View } from "@kam/api"
import { fireEvent, screen } from "@testing-library/react"
import { describe, expect, it, vi } from "vitest"
import { Toolbar } from "./Toolbar"
import { ViewEditBar } from "./ViewEditBar"
import { ViewTabs } from "./ViewTabs"
import { fakeBoard, fakeData, renderBoard } from "./boardFake"

const view = (part: Partial<View>) =>
    ({
        id: "v",
        slug: part.id ?? "v",
        name: "View",
        icon: "layers",
        layout: "board",
        search: "",
        priority: "",
        onlyMine: false,
        visibility: "private",
        projectDefault: false,
        position: 0,
        display: "{}",
        owned: true,
        canEdit: true,
        chosen: false,
        ...part,
    }) as View

const views = [
    view({
        id: "all",
        name: "All work",
        projectDefault: true,
        visibility: "project",
        owned: false,
        canEdit: false,
    }),
    view({
        id: "review",
        name: "Review queue",
        visibility: "project",
        owned: false,
        canEdit: false,
    }),
    view({ id: "mine", name: "My week" }),
]

function board(part: object = {}) {
    const base = fakeBoard({ data: fakeData({ views }) })
    return { ...base, views: { ...base.views, views, active: views[0], ...part } }
}

describe("ViewTabs", () => {
    it("shows the default view, then shared ones, then the reader's own, and opens one", () => {
        const open = vi.fn()
        renderBoard(<ViewTabs />, board({ open }))
        const tabs = screen.getAllByRole("tab")
        expect(tabs.map((tab) => tab.textContent)).toEqual([
            "All work",
            "Review queueShared",
            "My week",
        ])
        expect(tabs[0].getAttribute("aria-selected")).toBe("true")
        fireEvent.click(tabs[2])
        expect(open).toHaveBeenCalledWith("mine")
    })
})

describe("ViewEditBar", () => {
    it("lies over the views once the board differs from its view, and Cancel puts it back", () => {
        const reset = vi.fn()
        const stopEditing = vi.fn()
        renderBoard(<Toolbar />, board({ changed: true, unsaved: true, reset, stopEditing }))
        expect(screen.getByRole("group", { name: "Editing All work" })).toBeTruthy()
        fireEvent.click(screen.getByRole("button", { name: "Cancel" }))
        expect(reset).toHaveBeenCalled()
        expect(stopEditing).toHaveBeenCalled()
    })

    it("is not there while the board is its saved view", () => {
        renderBoard(<Toolbar />, board())
        expect(screen.queryByRole("group", { name: /^Editing/ })).toBeNull()
    })

    it("saves into a view the reader may edit, and leaves edit mode", () => {
        const save = vi.fn()
        const stopEditing = vi.fn()
        renderBoard(
            <ViewEditBar />,
            board({
                editing: true,
                changed: true,
                unsaved: true,
                active: views[2],
                save,
                stopEditing,
            }),
        )
        fireEvent.click(screen.getByRole("button", { name: "Save" }))
        expect(save).toHaveBeenCalled()
        expect(stopEditing).toHaveBeenCalled()
    })

    it("only saves as a new view when the reader can't edit this one", () => {
        renderBoard(<ViewEditBar />, board({ editing: true, changed: true, unsaved: true }))
        expect(screen.queryByRole("button", { name: "Save" })).toBeNull()
        expect(screen.getByRole("button", { name: "Save as new view" })).toBeTruthy()
    })
})

describe("ViewTabs menu", () => {
    it("offers Edit view, which turns edit mode on for that view", () => {
        const edit = vi.fn()
        renderBoard(<ViewTabs />, board({ edit }))
        fireEvent.contextMenu(screen.getAllByRole("tab")[2].parentElement!)
        fireEvent.click(screen.getByText("Edit view"))
        expect(edit).toHaveBeenCalledWith(views[2])
    })

    it("creates a new view at once", () => {
        const create = vi.fn()
        renderBoard(<ViewTabs />, board({ create }))
        fireEvent.click(screen.getByRole("button", { name: "New view" }))
        expect(create).toHaveBeenCalled()
    })
})
