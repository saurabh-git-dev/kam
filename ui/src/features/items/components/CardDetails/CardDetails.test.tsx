import { render, screen } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { describe, expect, it, vi } from "vitest"
import type { Item } from "../../boardDisplay"
import { CardDates, CardDetails, RestrictedLink } from "."

function item(change: Partial<Item>): Item {
    return {
        id: "i1",
        parentId: null,
        snoozedUntil: null,
        number: 1,
        priority: "none",
        assignedToMe: false,
        moduleId: null,
        cycleId: null,
        title: "One",
        stateId: "todo",
        startDate: "",
        dueDate: "",
        createdAt: "",
        updatedAt: "",
        archivedAt: null,
        assigneeIds: [],
        labelIds: [],
        ...change,
    }
}

const states = [
    { id: "todo", name: "Todo", stateGroup: "unstarted" },
    { id: "done", name: "Done", stateGroup: "completed" },
]

describe("The chips of a card", () => {
    it("counts the completed sub-items and opens one from its popup", async () => {
        const parent = item({ id: "p", number: 1, title: "Parent" })
        const children = [
            item({ id: "a", number: 2, title: "First", parentId: "p", stateId: "done" }),
            item({ id: "b", number: 3, title: "Second", parentId: "p" }),
        ]
        const openItem = vi.fn()
        render(
            <CardDetails
                item={parent}
                restricted={[]}
                items={[parent, ...children]}
                states={states}
                projectKey="ATL"
                byId={new Map([parent, ...children].map((one) => [one.id, one]))}
                childrenByParent={new Map([["p", children]])}
                links={[]}
                shows={() => true}
                url="/api/projects/ATL/items/p"
                openItem={openItem}
                labels={null}
            />,
        )
        await userEvent.click(screen.getByRole("button", { name: "Sub-items · 1 of 2 completed" }))
        await userEvent.click(screen.getByRole("button", { name: /Second/, hidden: true }))
        expect(openItem).toHaveBeenCalledWith("b")
    })

    it("hides what the display leaves out", () => {
        const one = item({ commentCount: 4 })
        const { rerender } = render(
            <CardDetails
                item={one}
                restricted={[]}
                items={[one]}
                states={states}
                projectKey="ATL"
                byId={new Map()}
                childrenByParent={new Map()}
                links={[]}
                shows={() => true}
                url=""
                openItem={vi.fn()}
                labels={null}
            />,
        )
        expect(screen.getByRole("button", { name: "Comments · 4" })).toBeTruthy()
        rerender(
            <CardDetails
                item={one}
                restricted={[]}
                items={[one]}
                states={states}
                projectKey="ATL"
                byId={new Map()}
                childrenByParent={new Map()}
                links={[]}
                shows={(property) => property !== "comments"}
                url=""
                openItem={vi.fn()}
                labels={null}
            />,
        )
        expect(screen.queryByRole("button", { name: "Comments · 4" })).toBeNull()
    })

    it("says the dates of an item", () => {
        render(<CardDates item={item({ dueDate: "2026-01-02" })} />)
        expect(screen.getByRole("button", { name: /^Due / })).toBeTruthy()
    })
})

describe("A link to an item the person can't open", () => {
    it("copies a request for access", async () => {
        const write = vi.fn().mockResolvedValue(undefined)
        Object.assign(navigator, { clipboard: { writeText: write } })
        render(
            <RestrictedLink
                itemKey="ATL-1"
                entry={{
                    itemId: "x",
                    displayKey: "SEC-4",
                    state: "In progress",
                    icon: "circle",
                    color: "#888",
                    direction: "Parent",
                }}
            />,
        )
        await userEvent.click(screen.getByRole("button", { name: /SEC-4/ }))
        await userEvent.click(
            screen.getByRole("button", { name: "Copy access request", hidden: true }),
        )
        expect(await screen.findByText("Request copied")).toBeTruthy()
    })
})
