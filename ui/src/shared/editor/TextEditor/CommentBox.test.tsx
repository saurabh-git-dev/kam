import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { act, fireEvent, render, screen, waitFor } from "@testing-library/react"
import { beforeAll, describe, expect, it, vi } from "vitest"
import { TextEditor } from "."

const none = () => ({ top: 0, bottom: 0, left: 0, right: 0, width: 0, height: 0 }) as DOMRect

beforeAll(() => {
    // jsdom lays nothing out. ProseMirror measures the cursor to scroll to it.
    Range.prototype.getBoundingClientRect = none
    Range.prototype.getClientRects = () => [] as unknown as DOMRectList
    document.elementFromPoint = () => null
})

function open(attach?: () => void) {
    render(
        <QueryClientProvider client={new QueryClient()}>
            <form>
                <TextEditor
                    label="Comment"
                    name="body"
                    tools={{ attach }}
                    corner={<button type="submit">Send</button>}
                />
                <button type="button">Elsewhere</button>
            </form>
        </QueryClientProvider>,
    )
    return screen.getByRole("textbox", { name: "Comment" })
}

const bar = () => screen.getByRole("toolbar", { hidden: true }).parentElement!

describe("comment box", () => {
    it("shows its tools while it has the focus, and hides them after", async () => {
        const box = open()
        expect(bar().hidden).toBe(true)
        act(() => box.focus())
        await waitFor(() => expect(bar().hidden).toBe(false))
        act(() => screen.getByRole("button", { name: "Elsewhere" }).focus())
        await waitFor(() => expect(bar().hidden).toBe(true))
    })

    it("keeps its tools while the focus is on them", async () => {
        const box = open()
        act(() => box.focus())
        await waitFor(() => expect(bar().hidden).toBe(false))
        act(() => screen.getByRole("button", { name: "Bold" }).focus())
        await new Promise((done) => requestAnimationFrame(done))
        expect(bar().hidden).toBe(false)
    })

    it("attaches files from its tools and keeps Send in its corner", async () => {
        const attach = vi.fn()
        const box = open(attach)
        act(() => box.focus())
        fireEvent.click(await screen.findByRole("button", { name: "Attach files" }))
        expect(attach).toHaveBeenCalled()
        expect(screen.getByRole("button", { name: "Send" })).toBeTruthy()
    })

    // Its rows (three on a desktop, one on a touch screen) are CSS media rules, which jsdom does not apply; the
    // browser test comment-box.spec.ts measures them.
    it("has a drag handle for its height", () => {
        open()
        const grip = screen.getByRole("separator", { name: "Height of comment" })
        fireEvent.keyDown(grip, { key: "ArrowDown" })
        expect(Number(grip.getAttribute("aria-valuenow"))).toBeGreaterThan(
            Number(grip.getAttribute("aria-valuemin")),
        )
        for (let step = 0; step < 20; step += 1) fireEvent.keyDown(grip, { key: "ArrowDown" })
        expect(grip.getAttribute("aria-valuenow")).toBe(grip.getAttribute("aria-valuemax"))
    })
})
