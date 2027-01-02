import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { fireEvent, render, screen } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { afterEach, describe, expect, it, vi } from "vitest"
import { NewItem } from "."

const backlog = { id: "b", name: "Backlog", stateGroup: "backlog" }
const labels = [{ id: "bug", name: "Bug", color: "#f00" }]
const templates = [
    {
        id: "t",
        name: "Bug report",
        title: "Bug: ",
        priority: "high",
        description: "",
        labelIds: ["bug"],
    },
]

function show(save = vi.fn()) {
    render(
        <QueryClientProvider client={new QueryClient()}>
            <NewItem
                ref={null}
                states={[backlog]}
                labels={labels}
                people={[]}
                modules={[]}
                cycles={[]}
                templates={templates}
                backlog={backlog}
                busy={false}
                save={save}
            />
        </QueryClientProvider>,
    )
    return save
}

afterEach(() => localStorage.clear())

describe("The new work item dialog", () => {
    it("adds an item in the backlog with what was typed", () => {
        const save = show()
        const title = screen.getByRole("textbox", { name: "Work item title", hidden: true })
        fireEvent.change(title, { target: { value: "Fix the menu" } })
        fireEvent.submit(title.closest("form")!)
        expect(save.mock.calls[0][0]).toMatchObject({
            title: "Fix the menu",
            stateId: "b",
            priority: "none",
            labelIds: [],
        })
    })

    it("fills the title, priority and labels from a template", async () => {
        const save = show()
        await userEvent.click(screen.getByRole("button", { name: "Template", hidden: true }))
        await userEvent.click(screen.getByRole("option", { name: "Bug report", hidden: true }))
        const title = screen.getByRole("textbox", { name: "Work item title", hidden: true })
        expect((title as HTMLInputElement).value).toBe("Bug: ")
        fireEvent.submit(title.closest("form")!)
        expect(save.mock.calls[0][0]).toMatchObject({
            priority: "high",
            labelIds: ["bug"],
            templateId: "t",
        })
    })

    it("remembers to stay open for another item", () => {
        show()
        fireEvent.click(screen.getByRole("checkbox", { name: "Add another", hidden: true }))
        expect(localStorage.getItem("kam.newItem.another")).toBe("true")
    })
})
