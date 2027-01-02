import { act, fireEvent, screen, waitFor } from "@testing-library/react"
import { afterEach, beforeAll, beforeEach, describe, expect, it, vi } from "vitest"
import { itemsApi } from "../../../../shared/api/hooks/items"
import { memoryOutbox } from "../../../../shared/lib/outbox"
import { box, first, laidOut, open, press, send, waiting, write } from "./composerTesting"
import type { Entry } from "./context"

// The editor is there at once, as if writing had started.
vi.mock("../../../../shared/editor/LazyTextEditor", async () => ({
    TextEditor: (await import("../../../../shared/editor/TextEditor")).TextEditor,
}))

const post = vi.spyOn(itemsApi, "comment")
const read = vi.spyOn(itemsApi, "itemComments")
const change = vi.spyOn(itemsApi, "editComment")

const middle = { ...first, id: 5, name: "Alan", actorId: "p3", newValue: "On it", replyTo: 4 }
const last = {
    ...first,
    id: 7,
    name: "Lin",
    actorId: "p4",
    newValue: "Thanks",
    replyTo: 4,
    answers: 4,
}
const mine = {
    ...first,
    id: 9,
    name: "Ada",
    actorId: "p1",
    mine: true,
    newValue: "Old words",
} as Entry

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

const chip = () => screen.queryByRole("button", { name: "Stop replying" })
const thread = () => document.getElementById("comment-4")!

describe("replying in the box at the bottom", () => {
    it("adds a reply to the first comment at the end of its thread", async () => {
        open(memoryOutbox(), [first, middle, last])
        await press("Reply to Grace")
        expect(screen.getByText(/Replying to/)).toBeTruthy()
        await send("Is it every browser?", "Reply")
        expect(post.mock.calls[0][0]).toMatchObject({ body: { replyTo: 4 } })
        expect(thread().contains(waiting()[0])).toBe(true)
        const order = [...thread().querySelectorAll("[id^=comment-], [id^=waiting-]")]
        expect(order.at(-1)).toBe(waiting()[0])
        expect(chip()).toBeNull()
    })

    it("adds a reply to a middle message at the end of the thread, answering that message", async () => {
        open(memoryOutbox(), [first, middle, last])
        await press("Reply to Alan")
        await send("On which build?", "Reply")
        expect(post.mock.calls[0][0]).toMatchObject({ body: { replyTo: 5 } })
        const order = [...thread().querySelectorAll("[id^=comment-], [id^=waiting-]")]
        expect(order.map((one) => one.id.split("-")[0])).toEqual(["comment", "comment", "waiting"])
    })

    it("keeps the text when it answers another comment, and on ✕", async () => {
        open(memoryOutbox(), [first, middle])
        await press("Reply to Grace")
        write("Half-written text")
        await press("Reply to Alan")
        expect(chip()!.parentElement!.textContent).toBe("Replying to Alan: On it")
        expect(box().textContent).toBe("Half-written text")
        await press("Stop replying")
        expect(chip()).toBeNull()
        expect(box().textContent).toBe("Half-written text")
        expect(screen.getByRole("button", { name: "Comment" })).toBeTruthy()
    })

    it("stops replying with Esc and keeps the text", async () => {
        open()
        await press("Reply to Grace")
        write("Kept")
        act(() => void fireEvent.keyDown(box(), { key: "Escape" }))
        expect(chip()).toBeNull()
        expect(box().textContent).toBe("Kept")
    })

    it("still answers the same comment after a reload", async () => {
        const view = open()
        await press("Reply to Grace")
        write("Yes")
        view.unmount()
        open()
        expect(chip()).toBeTruthy()
        expect(box().textContent).toBe("Yes")
        expect(screen.getByRole("button", { name: "Reply" })).toBeTruthy()
    })
})

async function edit() {
    await press("More for the comment by Ada")
    await act(async () => {
        fireEvent.click(await screen.findByRole("menuitem", { name: "Edit", hidden: true }))
        await vi.advanceTimersByTimeAsync(50)
    })
}

describe("editing in the box at the bottom", () => {
    it("loads the comment's text and saves it", async () => {
        change.mockResolvedValue(undefined as never)
        open(memoryOutbox(), [first, mine])
        await edit()
        expect(box("Edit comment").textContent).toBe("Old words")
        expect(screen.getByText(/editing below/)).toBeTruthy()
        write(" now", "Edit comment")
        await press("Save comment")
        await waitFor(() => expect(change).toHaveBeenCalled())
        expect(change.mock.calls[0][0]).toMatchObject({ comment: "9" })
        await waitFor(() =>
            expect(screen.queryByRole("textbox", { name: "Edit comment" })).toBeNull(),
        )
    })

    it("cancels with Esc and leaves the comment as it was", async () => {
        open(memoryOutbox(), [first, mine])
        await edit()
        write("Changed ", "Edit comment")
        act(() => void fireEvent.keyDown(box("Edit comment"), { key: "Escape" }))
        expect(screen.queryByRole("textbox", { name: "Edit comment" })).toBeNull()
        expect(change).not.toHaveBeenCalled()
        expect(document.getElementById("comment-9")!.textContent).toContain("Old words")
    })

    it("puts an unsent draft aside and gives it back, with whom it answers", async () => {
        open(memoryOutbox(), [first, mine])
        await press("Reply to Grace")
        write("My draft")
        await edit()
        expect(box("Edit comment").textContent).toBe("Old words")
        await press("Stop editing")
        expect(box().textContent).toBe("My draft")
        expect(chip()).toBeTruthy()
    })
})
