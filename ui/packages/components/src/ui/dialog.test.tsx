import { render, screen, waitFor } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { describe, expect, it } from "vitest"

import {
    Dialog,
    DialogBody,
    DialogContent,
    DialogDescription,
    DialogFooter,
    DialogTitle,
    DialogTrigger,
} from "./dialog"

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

    it("asks before it drops unsaved changes", async () => {
        render(
            <Dialog dirty defaultOpen>
                <DialogContent>
                    <DialogTitle>Edit</DialogTitle>
                    <DialogBody>
                        <input aria-label="Name" />
                    </DialogBody>
                    <DialogFooter>
                        <button type="button">Save</button>
                    </DialogFooter>
                </DialogContent>
            </Dialog>,
        )
        await screen.findByRole("dialog", dialog)
        await userEvent.keyboard("{Escape}")
        expect(screen.getByText("Discard changes?")).toBeTruthy()
        expect(screen.queryByRole("button", { name: "Save", hidden: true })).toBeNull()
        await userEvent.click(screen.getByRole("button", { name: "Keep editing", hidden: true }))
        expect(screen.getByRole("dialog", dialog).hasAttribute("data-open")).toBe(true)
        await userEvent.keyboard("{Escape}")
        await userEvent.click(screen.getByRole("button", { name: "Discard", hidden: true }))
        await waitFor(() => expect(screen.queryByRole("dialog", dialog)).toBeNull())
    })

    it("stays open while it saves", async () => {
        render(
            <Dialog busy defaultOpen>
                <DialogContent>
                    <DialogTitle>Edit</DialogTitle>
                </DialogContent>
            </Dialog>,
        )
        const shown = await screen.findByRole("dialog", dialog)
        await userEvent.keyboard("{Escape}")
        expect(shown.hasAttribute("data-open")).toBe(true)
        const close = screen.getByRole("button", { name: "Close", hidden: true })
        expect(
            close.hasAttribute("disabled") || close.getAttribute("aria-disabled") === "true",
        ).toBe(true)
    })

    it("says what it is for, and how it fits the screen", async () => {
        render(
            <Dialog defaultOpen>
                <DialogContent kind="steps">
                    <DialogTitle>New reminder</DialogTitle>
                </DialogContent>
            </Dialog>,
        )
        const shown = await screen.findByRole("dialog", dialog)
        expect(shown.dataset.kind).toBe("steps")
        expect(shown.dataset.size).toBe("md")
        expect(shown.hasAttribute("data-pinned")).toBe(true)
    })
})
