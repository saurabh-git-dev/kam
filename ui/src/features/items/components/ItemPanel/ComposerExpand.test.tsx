import { act, fireEvent, screen, waitFor } from "@testing-library/react"
import { afterEach, beforeAll, beforeEach, describe, expect, it, vi } from "vitest"
import { itemsApi } from "../../../../shared/api/hooks/items"
import { memoryOutbox } from "../../../../shared/lib/outbox"
import type { Editor } from "@tiptap/react"
import { first, laidOut, open, waiting, write } from "./composerTesting"
import type { Entry } from "./context"

// The editor is there at once, as if writing had started.
vi.mock("../../../../shared/editor/LazyTextEditor", async () => ({
    TextEditor: (await import("../../../../shared/editor/TextEditor")).TextEditor,
}))

const post = vi.spyOn(itemsApi, "comment")
const read = vi.spyOn(itemsApi, "itemComments")
const change = vi.spyOn(itemsApi, "editComment")
const mine = { ...first, id: 9, name: "Ada", actorId: "p1", mine: true, newValue: "Old words" }

beforeAll(laidOut)
beforeEach(() => {
    localStorage.clear()
    vi.useFakeTimers({ shouldAdvanceTime: true })
    read.mockResolvedValue({ comments: [], next: null })
    post.mockImplementation(() => new Promise(() => {}))
})
afterEach(() => {
    vi.useRealTimers()
    vi.clearAllMocks()
})

// The dialog's parts count as hidden in jsdom, which runs none of its opening animation.
const large = () => screen.queryByRole("dialog", { hidden: true })
const box = (label = "Comment") =>
    screen.getByRole("textbox", { name: label, hidden: true }) as HTMLElement & { editor: Editor }
const press = (name: string) =>
    act(async () => {
        fireEvent.click(screen.getByRole("button", { name, hidden: true }))
        await vi.advanceTimersByTimeAsync(50)
    })
const keys = (init: KeyboardEventInit, label = "Comment") =>
    act(async () => {
        fireEvent.keyDown(box(label), init)
        await vi.advanceTimersByTimeAsync(50)
    })
const expand = (label?: string) => keys({ key: "E", ctrlKey: true, shiftKey: true }, label)

describe("the large comment box", () => {
    it("takes the text, the reply and the cursor, and gives them back", async () => {
        open(memoryOutbox(), [first])
        await press("Reply to Grace")
        write("Half-written text")
        act(() => void box().editor.commands.setTextSelection(5))
        await press("Expand")
        expect(large()!.textContent).toContain("Replying to Grace")
        expect(box().textContent).toBe("Half-written text")
        expect(box().editor.state.selection.from).toBe(5)
        await press("Collapse")
        expect(large()).toBeNull()
        expect(box().textContent).toBe("Half-written text")
        expect(box().editor.state.selection.from).toBe(5)
        expect(screen.getByRole("button", { name: "Stop replying" })).toBeTruthy()
    })

    it("opens and closes with Ctrl+Shift+E, and Esc makes it small without losing anything", async () => {
        open()
        write("Kept")
        await expand()
        expect(large()!.textContent).toContain("New comment")
        await keys({ key: "Escape" })
        expect(large()).toBeNull()
        expect(box().textContent).toBe("Kept")
        await expand()
        await expand()
        expect(large()).toBeNull()
    })

    it("sends a reply from the large box, into its thread, and closes", async () => {
        open(memoryOutbox(), [first])
        await press("Reply to Grace")
        write("From the window")
        await expand()
        await press("Reply")
        expect(post.mock.calls[0][0]).toMatchObject({ body: { replyTo: 4 } })
        expect(large()).toBeNull()
        expect(document.getElementById("comment-4")!.contains(waiting()[0])).toBe(true)
        expect(box().textContent).toBe("")
    })

    it("saves an edit from the large box", async () => {
        change.mockResolvedValue(undefined as never)
        open(memoryOutbox(), [first, mine as Entry])
        await press("More for the comment by Ada")
        await act(async () => {
            fireEvent.click(await screen.findByRole("menuitem", { name: "Edit", hidden: true }))
            await vi.advanceTimersByTimeAsync(50)
        })
        await expand("Edit comment")
        expect(large()!.textContent).toContain("Editing comment")
        expect(box("Edit comment").textContent).toBe("Old words")
        await press("Save comment")
        await waitFor(() => expect(change).toHaveBeenCalled())
        await waitFor(() => expect(large()).toBeNull())
    })
})
