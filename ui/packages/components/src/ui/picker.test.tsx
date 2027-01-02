import { fireEvent, render, screen } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { describe, expect, it, vi } from "vitest"

import { Menu } from "./menu"
import { Picker } from "./picker"

// jsdom has no Popover API, so an open popup counts as hidden to Testing Library.
const hidden = { hidden: true }

const options = [
    { value: "backlog", label: "Backlog", group: "Not started" },
    { value: "todo", label: "Todo", group: "Not started" },
    { value: "progress", label: "In progress", group: "Started" },
    { value: "done", label: "Done", group: "Finished" },
]

// Longer than 7, so its groups fold.
const manyOptions = [
    ...options,
    ...["Shipped", "Closed", "Dropped", "Merged"].map((label) => ({
        value: label.toLowerCase(),
        label,
        group: "Finished",
    })),
]

async function openPicker(onChange = vi.fn(), multiple = false, list = options) {
    render(
        <Picker
            label="Status"
            options={list}
            value={multiple ? [] : "todo"}
            multiple={multiple}
            search
            onChange={onChange}
            trigger={<button type="button">Status</button>}
        />,
    )
    await userEvent.click(screen.getByRole("button", { name: "Status" }))
    return screen.findByRole("combobox", hidden)
}

const optionNames = () => screen.getAllByRole("option", hidden).map((option) => option.textContent)

describe("Picker", () => {
    it("chooses the first option with Enter, and skips the group headings with the arrows", async () => {
        const onChange = vi.fn()
        const search = await openPicker(onChange)
        fireEvent.keyDown(search, { key: "ArrowDown" })
        fireEvent.keyDown(search, { key: "ArrowDown" })
        fireEvent.keyDown(search, { key: "Enter" })
        expect(onChange).toHaveBeenCalledWith("progress", expect.anything())
    })

    it("filters as the person types, and Enter takes the first match", async () => {
        const onChange = vi.fn()
        const search = await openPicker(onChange)
        fireEvent.change(search, { target: { value: "do" } })
        expect(optionNames()).toEqual(["Todo", "Done"])
        fireEvent.keyDown(search, { key: "Enter" })
        // Todo is already the value, so choosing it again changes nothing.
        expect(onChange).not.toHaveBeenCalled()
    })

    it("folds a group of a long list from its heading, and a search opens it again", async () => {
        const search = await openPicker(vi.fn(), false, manyOptions)
        expect(screen.getByText("Not started").textContent).toBe("Not started")
        await userEvent.click(screen.getByText("Not started"))
        expect(optionNames()).toEqual([
            "In progress",
            "Done",
            "Shipped",
            "Closed",
            "Dropped",
            "Merged",
        ])
        expect(screen.getByText("Not started").textContent).toBe("Not started2")
        fireEvent.change(search, { target: { value: "back" } })
        expect(optionNames()).toEqual(["Backlog"])
    })

    it("keeps every group of a short list open", async () => {
        await openPicker()
        await userEvent.click(screen.getByText("Not started"))
        expect(optionNames()).toEqual(["Backlog", "Todo", "In progress", "Done"])
    })

    it("stays open for several values", async () => {
        const onChange = vi.fn()
        await openPicker(onChange, true)
        await userEvent.click(screen.getByRole("option", { name: /Done/, ...hidden }))
        await userEvent.click(screen.getByRole("option", { name: /Todo/, ...hidden }))
        expect(onChange.mock.calls.map((call) => call[0])).toEqual(["done", "todo"])
        expect(screen.getByRole("combobox", hidden)).toBeTruthy()
    })
})

describe("Menu", () => {
    it("searches the rows of its submenus too", async () => {
        const chose = vi.fn()
        render(
            <Menu
                label="Actions"
                trigger={<button type="button">Actions</button>}
                items={[
                    {
                        value: "state",
                        label: "Status",
                        items: options.map((option) => ({
                            ...option,
                            onSelect: () => chose(option.value),
                        })),
                    },
                    { value: "link", label: "Copy link", onSelect: () => chose("link") },
                ]}
            />,
        )
        await userEvent.click(screen.getByRole("button", { name: "Actions" }))
        const search = await screen.findByRole("combobox", hidden)
        expect(optionNames()).toEqual(["Status", "Copy link"])
        fireEvent.change(search, { target: { value: "prog" } })
        expect(optionNames()).toEqual(["In progress"])
        fireEvent.keyDown(search, { key: "Enter" })
        expect(chose).toHaveBeenCalledWith("progress")
    })
})
