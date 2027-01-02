import { fireEvent, render, screen } from "@testing-library/react"
import { beforeAll, describe, expect, it, vi } from "vitest"
import { CommandDialog } from "./CommandDialog"

const push = vi.fn()
vi.mock("@tanstack/react-router", async (original) => ({
    ...(await original<typeof import("@tanstack/react-router")>()),
    useRouter: () => ({ history: { push } }),
}))

beforeAll(() => {
    Element.prototype.scrollIntoView = vi.fn()
})

// jsdom has no Popover API, so what is in an open dialog counts as hidden to Testing Library.
const hidden = { hidden: true }

function menu() {
    const inbox = vi.fn()
    const board = vi.fn()
    render(
        <CommandDialog
            title="Commands"
            onDismiss={vi.fn()}
            commands={[
                { id: "board", label: "Board", group: "Layout", run: board },
                { id: "inbox", label: "Inbox", group: "Go to", shortcut: "go-inbox", run: inbox },
            ]}
        />,
    )
    return { field: screen.getByRole("combobox", hidden), inbox, board }
}

const selected = () => screen.getByRole("option", { selected: true, hidden: true }).textContent

describe("the command menu", () => {
    it("shows the first match as the one Enter runs, and the arrows move from it", () => {
        const { field, inbox } = menu()
        expect(selected()).toBe("Board")
        fireEvent.keyDown(field, { key: "ArrowDown" })
        expect(selected()).toMatch(/^Inbox/)
        fireEvent.keyDown(field, { key: "Enter" })
        expect(inbox).toHaveBeenCalled()
    })

    it("shows a command's keys on its row", () => {
        menu()
        expect(
            screen.getByRole("option", { name: /Inbox/, hidden: true }).querySelector("kbd"),
        ).toBeTruthy()
    })

    it("offers a search for text that matches no command, and Enter runs it", () => {
        const { field, board } = menu()
        fireEvent.change(field, { target: { value: "release plan" } })
        expect(selected()).toBe("Search for 'release plan'")
        fireEvent.keyDown(field, { key: "Enter" })
        expect(push).toHaveBeenCalledWith("/search?q=release%20plan")
        expect(board).not.toHaveBeenCalled()
    })
})
