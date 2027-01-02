import type { Comment, CommentInput } from "@kam/api"
import { fireEvent, screen, waitFor, within } from "@testing-library/react"
import { afterEach, beforeAll, beforeEach, describe, expect, it, vi } from "vitest"
import { itemsApi } from "../../../../shared/api/hooks/items"
import { memoryOutbox } from "../../../../shared/lib/outbox"
import { Refused, unreachable } from "../../../../shared/lib/request"
import { box, laidOut, open, pass, press, send, url, waiting, write } from "./composerTesting"

// The editor is there at once, as if writing had started.
vi.mock("../../../../shared/editor/LazyTextEditor", async () => ({
    TextEditor: (await import("../../../../shared/editor/TextEditor")).TextEditor,
}))
vi.mock("../../../../shared/editor/uploadFile", () => ({
    uploadFile: vi.fn(async () => "f1"),
    uploadDraft: vi.fn(async () => "d1"),
}))

const post = vi.spyOn(itemsApi, "comment")
const read = vi.spyOn(itemsApi, "itemComments")

beforeAll(laidOut)
beforeEach(() => {
    localStorage.clear()
    vi.useFakeTimers({ shouldAdvanceTime: true })
    read.mockResolvedValue({ comments: [], next: null })
})
afterEach(() => {
    vi.useRealTimers()
    post.mockReset()
    read.mockReset()
})

const bodies = () => post.mock.calls.map(([call]) => (call as { body: CommentInput }).body.body)

describe("a comment on its way", () => {
    it("leaves the box at once and shows as sending until kam has it", async () => {
        post.mockImplementation(() => new Promise((done) => setTimeout(done, 1_000)))
        const { onSave } = open()
        await send("Hello there")
        expect(box().textContent).toBe("")
        expect(waiting()).toHaveLength(1)
        expect(waiting()[0].textContent).toContain("Hello there")
        expect(waiting()[0].textContent).toContain("Sending…")
        await pass(1_000)
        await waitFor(() => expect(waiting()).toHaveLength(0))
        expect(onSave).toHaveBeenCalled()
    })

    it("sends a reply from the box at the bottom into its thread, and empties the box", async () => {
        post.mockImplementation(() => new Promise(() => {}))
        open()
        await press("Reply to Grace")
        await send("Yes", "Reply")
        expect(screen.queryByRole("button", { name: "Stop replying" })).toBeNull()
        expect(box().textContent).toBe("")
        expect(document.getElementById("comment-4")!.contains(waiting()[0])).toBe(true)
        expect(post.mock.calls[0][0]).toMatchObject({ body: { body: "Yes", replyTo: 4 } })
    })
})

const refuse = () => post.mockRejectedValue(new Refused(404, "That does not exist any more."))

describe("a comment that was not sent", () => {
    it("says so with kam's own words", async () => {
        refuse()
        open()
        await send("Hello")
        expect(waiting()[0].textContent).toContain("Not sent")
        expect(within(waiting()[0]).getByRole("alert").textContent).toBe(
            "That does not exist any more.",
        )
        expect(screen.queryByText(/project access/)).toBeNull()
    })

    it("shows as sending during the automatic tries", async () => {
        post.mockRejectedValue(unreachable())
        open()
        await send("Hello")
        await pass(7_000)
        expect(waiting()[0].textContent).toContain("Sending…")
        await pass(1_000)
        expect(waiting()[0].textContent).toContain("Not sent")
        expect(post).toHaveBeenCalledTimes(3)
    })

    it("goes out with Retry", async () => {
        refuse()
        open()
        await send("Hello")
        post.mockResolvedValue()
        await press("Retry")
        await waitFor(() => expect(waiting()).toHaveLength(0))
        expect(bodies()).toEqual(["Hello", "Hello"])
    })

    it("is dropped by Retry when it did arrive", async () => {
        refuse()
        open()
        await send("Hello")
        const there = { id: 9, author: { id: "p1", name: "Ada" }, body: "Hello", replyTo: null }
        read.mockResolvedValue({ comments: [there as Comment], next: null })
        await press("Retry")
        await waitFor(() => expect(waiting()).toHaveLength(0))
        expect(post).toHaveBeenCalledTimes(1)
    })

    it("goes back in the box with Edit, below what is there, and leaves an empty box once sent", async () => {
        refuse()
        const { store } = open()
        await send("First")
        write("Second")
        await press("Edit")
        expect(waiting()).toHaveLength(0)
        expect(await store.list()).toEqual([])
        const texts = [...box().querySelectorAll("p")].map((one) => one.textContent)
        expect(texts).toEqual(["Second", "First"])
        post.mockResolvedValue()
        await press("Comment")
        expect(box().textContent).toBe("")
        expect(bodies().at(-1)).toBe("Second\n\nFirst")
    })

    it("keeps its files with Edit", async () => {
        refuse()
        open()
        fireEvent.change(screen.getByLabelText("Files for comment"), {
            target: { files: [new File(["x"], "log.txt")] },
        })
        await press("Comment")
        expect(within(waiting()[0]).getByText("log.txt")).toBeTruthy()
        await press("Edit")
        expect(waiting()).toHaveLength(0)
        expect(screen.getByRole("button", { name: "Remove log.txt" })).toBeTruthy()
    })

    it("goes back in the box as a reply with Edit", async () => {
        refuse()
        open()
        await press("Reply to Grace")
        await send("Yes", "Reply")
        await press("Edit")
        expect(box().textContent).toBe("Yes")
        expect(screen.getByRole("button", { name: "Stop replying" })).toBeTruthy()
    })

    it("goes away with Delete", async () => {
        refuse()
        const { store } = open()
        await send("Hello")
        await press("Delete")
        expect(waiting()).toHaveLength(0)
        expect(await store.list()).toEqual([])
        expect(post).toHaveBeenCalledTimes(1)
    })
})

it("shows what was not sent before a reload, and sends nothing by itself", async () => {
    const written = {
        author: "p1",
        item: url,
        replyTo: null,
        thread: null,
        body: "Before the reload",
        attachments: [],
        images: [],
        after: 4,
        twins: 0,
        createdAt: Date.now(),
        state: "sending" as const,
        problem: "",
    }
    const reply = { ...written, localId: "b", body: "To an older one", replyTo: 2, thread: 2 }
    open(memoryOutbox([{ ...written, localId: "a" }, reply]))
    await pass(60_000)
    expect([...waiting()].map((one) => one.textContent)).toEqual([
        expect.stringContaining("To an older one"),
        expect.stringContaining("Before the reload"),
    ])
    expect(screen.getAllByText("Not sent")).toHaveLength(2)
    expect(screen.getByText("Reply to an earlier comment")).toBeTruthy()
    expect(post).not.toHaveBeenCalled()
})
