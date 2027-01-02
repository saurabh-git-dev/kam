import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { fireEvent, render, screen, waitFor } from "@testing-library/react"
import { beforeAll, describe, expect, it, vi } from "vitest"
import { FileForm } from "./FileForm"

// The editor is there at once, as if writing had started.
vi.mock("./LazyTextEditor", async () => ({ TextEditor: (await import("./TextEditor")).TextEditor }))

const none = () => ({ top: 0, bottom: 0, left: 0, right: 0, width: 0, height: 0 }) as DOMRect

beforeAll(() => {
    // jsdom lays nothing out and has no Popover API.
    Range.prototype.getBoundingClientRect = none
    Range.prototype.getClientRects = () => [] as unknown as DOMRectList
    document.elementFromPoint = () => null
    HTMLElement.prototype.showPopover = function () {}
})

/** A comment edit whose save ends when the test says, as saving and reading the comments again would. */
function editing() {
    let end = { done: () => {}, fail: (_: Error) => {} }
    const save = () =>
        new Promise<void>((resolve, reject) => {
            end = { done: resolve, fail: reject }
        })
    render(
        <QueryClientProvider client={new QueryClient()}>
            <FileForm
                itemURL="/projects/A/items/1"
                canAttach={false}
                label="Edit comment"
                defaultValue="Old text"
                rows={3}
                required
                submit="Save comment"
                save={save}
                cancel={() => {}}
            />
        </QueryClientProvider>,
    )
    const button = screen.getByRole("button", { name: "Save comment" })
    fireEvent.click(button)
    const text = () => button.closest("form")!.querySelector("[inert]")
    return { button, text, end: () => end }
}

describe("Saving a comment", () => {
    it("keeps the text and its buttons still, and Save working, until the comments are read again", async () => {
        const { button, text, end } = editing()
        await waitFor(() => expect(button.getAttribute("aria-busy")).toBe("true"))
        expect((button as HTMLButtonElement).disabled).toBe(true)
        expect(text()).not.toBeNull()
        end().done()
        await waitFor(() => expect(button.getAttribute("aria-busy")).toBe("false"))
    })

    it("gives the text back with the error when saving fails", async () => {
        const { button, text, end } = editing()
        await waitFor(() => expect(button.getAttribute("aria-busy")).toBe("true"))
        end().fail(new Error("Could not save the comment."))
        await screen.findByRole("alert")
        expect((button as HTMLButtonElement).disabled).toBe(false)
        expect(text()).toBeNull()
        expect(screen.getByText("Old text")).toBeTruthy()
    })
})
