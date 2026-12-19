import { render, screen, waitFor } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { describe, expect, it } from "vitest"

import { Dialog, DialogContent, DialogDescription, DialogTitle, DialogTrigger } from "./dialog"

// jsdom has no Popover API, so an open dialog counts as hidden to Testing Library. Its own state says it is open.
const dialog = { hidden: true }

function Example() {
    return (
        <Dialog>
            <DialogTrigger>Open</DialogTrigger>
            <DialogContent>
                <DialogTitle>Rename</DialogTitle>
                <DialogDescription>Give the page a new name.</DialogDescription>
                <input aria-label="Name" />
            </DialogContent>
        </Dialog>
    )
}

describe("Dialog", () => {
    it("opens from its trigger as a labelled dialog", async () => {
        render(<Example />)
        expect(screen.queryByRole("dialog", dialog)).toBeNull()
        await userEvent.click(screen.getByRole("button", { name: "Open" }))
        const shown = await screen.findByRole("dialog", dialog)
        expect(shown.hasAttribute("data-open")).toBe(true)
        // WAI-ARIA dialog pattern: the title names it and the description describes it.
        expect(shown.getAttribute("aria-labelledby")).toBe(screen.getByText("Rename").id)
        expect(shown.getAttribute("aria-describedby")).toBe(
            screen.getByText("Give the page a new name.").id,
        )
    })

    it("closes with Escape and with its close button", async () => {
        render(<Example />)
        await userEvent.click(screen.getByRole("button", { name: "Open" }))
        await screen.findByRole("dialog", dialog)
        await userEvent.keyboard("{Escape}")
        await waitFor(() => expect(screen.queryByRole("dialog", dialog)).toBeNull())

        await userEvent.click(screen.getByRole("button", { name: "Open" }))
        await screen.findByRole("dialog", dialog)
        await userEvent.click(screen.getByRole("button", { name: "Close", hidden: true }))
        await waitFor(() => expect(screen.queryByRole("dialog", dialog)).toBeNull())
    })
})
