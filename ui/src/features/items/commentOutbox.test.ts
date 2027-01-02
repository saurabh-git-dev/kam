import type { Comment, CommentInput } from "@kam/api"
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"
import { itemsApi } from "../../shared/api/hooks/items"
import { memoryOutbox } from "../../shared/lib/outbox"
import { Refused, unreachable } from "../../shared/lib/request"
import { CommentOutbox, type NewComment } from "./commentOutbox"

const check = vi.hoisted(() => vi.fn())
const upload = vi.hoisted(() => ({ uploadFile: vi.fn(), uploadDraft: vi.fn() }))
vi.mock("../../shared/api/hooks/wiki", () => ({ checkTextFiles: check }))
vi.mock("../../shared/editor/uploadFile", () => upload)

const item = "/api/v1/projects/ATL/items/i1"
const written = (body: string, change: Partial<NewComment> = {}): NewComment => ({
    author: "me",
    item,
    replyTo: null,
    thread: null,
    body,
    attachments: [],
    images: [],
    after: 10,
    ...change,
})
const saved = (id: number, body: string, change: Partial<Comment> = {}) =>
    ({ id, author: { id: "me", name: "Ada" }, body, replyTo: null, ...change }) as Comment
const lost = () => Promise.reject(unreachable())
const file = (name: string) => new File(["x"], name, { type: "image/png" })

/** What the item holds. */
let there: Comment[] = []
const posted: CommentInput[] = []
const post = vi.spyOn(itemsApi, "comment")
const read = vi.spyOn(itemsApi, "itemComments")

beforeEach(() => {
    vi.useFakeTimers()
    there = []
    posted.length = 0
    post.mockImplementation(async ({ body }) => void posted.push(body))
    read.mockImplementation(async () => ({ comments: there, next: null }))
    check.mockResolvedValue({ files: [] })
})
afterEach(() => {
    vi.useRealTimers()
    vi.resetAllMocks()
})

function start() {
    const store = memoryOutbox()
    const outbox = new CommentOutbox(store)
    /** Writes a comment and starts sending it; the outcome is on its row. */
    const write = async (one: NewComment) => {
        const id = await outbox.add(one)
        const done = outbox.send(id).then(
            () => "sent",
            () => "failed",
        )
        return { id, done }
    }
    const row = (id: string) => outbox.list().find((one) => one.localId === id)
    return { store, outbox, write, row }
}

/** A comment that failed because the connection was lost. */
async function failed(one: NewComment) {
    const all = start()
    post.mockImplementation(lost)
    const { id, done } = await all.write(one)
    await vi.advanceTimersByTimeAsync(8_000)
    await done
    post.mockClear()
    post.mockImplementation(async ({ body }) => void posted.push(body))
    return { ...all, id }
}

describe("sending", () => {
    it("keeps the comment in the store until kam has it, and shows it until it is read back", async () => {
        const { store, outbox, write, row } = start()
        post.mockImplementationOnce(() => new Promise((done) => setTimeout(done, 100)))
        const { id, done } = await write(written("Hello"))
        await vi.advanceTimersByTimeAsync(0)
        expect(await store.get(id)).toMatchObject({ body: "Hello", state: "sending" })
        await vi.advanceTimersByTimeAsync(100)
        expect(await done).toBe("sent")
        expect(await store.list()).toEqual([])
        expect(row(id)?.state).toBe("sending")
        outbox.drop(id)
        expect(outbox.list()).toEqual([])
    })

    it("tries again after 3 and 5 seconds when kam cannot be reached, then stops", async () => {
        const { store, write, row } = start()
        post.mockImplementation(lost)
        const { id, done } = await write(written("Hello"))
        await vi.advanceTimersByTimeAsync(2_999)
        expect(post).toHaveBeenCalledTimes(1)
        await vi.advanceTimersByTimeAsync(1)
        expect(post).toHaveBeenCalledTimes(2)
        await vi.advanceTimersByTimeAsync(4_999)
        expect(post).toHaveBeenCalledTimes(2)
        await vi.advanceTimersByTimeAsync(1)
        expect(await done).toBe("failed")
        expect(row(id)).toMatchObject({ state: "failed", problem: unreachable().message })
        expect(await store.get(id)).toMatchObject({ state: "failed" })
        await vi.advanceTimersByTimeAsync(600_000)
        expect(post).toHaveBeenCalledTimes(3)
    })

    it.each([429, 500, 503])("tries again after an answer with status %i", async (status) => {
        const { write } = start()
        post.mockImplementationOnce(() => Promise.reject(new Refused(status, "Busy.")))
        const { done } = await write(written("Hello"))
        await vi.advanceTimersByTimeAsync(3_000)
        expect(await done).toBe("sent")
        expect(posted).toHaveLength(1)
    })

    it("fails at once with kam's own words when it refuses", async () => {
        const { write, row } = start()
        post.mockImplementation(() => Promise.reject(new Refused(404, "That does not exist.")))
        const { id, done } = await write(written("Hello"))
        expect(await done).toBe("failed")
        expect(row(id)).toMatchObject({ state: "failed", problem: "That does not exist." })
        expect(post).toHaveBeenCalledTimes(1)
    })

    it("uploads each file once, also when a later step fails", async () => {
        const { write } = start()
        upload.uploadFile.mockResolvedValueOnce("f1").mockRejectedValueOnce(unreachable())
        upload.uploadFile.mockResolvedValueOnce("f2")
        const attachments = [
            { name: "a.png", file: file("a.png") },
            { name: "b.png", file: file("b.png") },
        ]
        const { done } = await write(written("", { attachments }))
        await vi.advanceTimersByTimeAsync(3_000)
        expect(await done).toBe("sent")
        expect(upload.uploadFile).toHaveBeenCalledTimes(3)
        expect(posted).toEqual([{ body: "", files: ["f1", "f2"], replyTo: null }])
    })

    it("uploads a pasted image again when kam no longer has it", async () => {
        const { write } = start()
        const picture = file("shot.png")
        check.mockResolvedValue({ files: [{ id: "old", use: "unavailable" }] })
        upload.uploadDraft.mockResolvedValue("new")
        const images = [{ id: "old", file: picture }]
        const { done } = await write(written("See ![shot](file:old)", { images }))
        expect(await done).toBe("sent")
        expect(upload.uploadDraft).toHaveBeenCalledWith(picture)
        expect(posted[0].body).toBe("See ![shot](file:new)")
    })

    it("sends nothing more once the person signed out", async () => {
        const { store, outbox, write } = start()
        post.mockImplementationOnce(lost)
        await write(written("Hello"))
        await vi.advanceTimersByTimeAsync(0)
        await outbox.clear()
        await vi.advanceTimersByTimeAsync(10_000)
        expect(post).toHaveBeenCalledTimes(1)
        expect(await store.list()).toEqual([])
    })
})

describe("the order", () => {
    it("holds a later comment back while an earlier one is being tried, and lets it go once that failed", async () => {
        const { write } = start()
        post.mockImplementation(async ({ body }) => {
            if (body.body === "First") throw unreachable()
            posted.push(body)
        })
        const first = await write(written("First"))
        const second = await write(written("Second"))
        await vi.advanceTimersByTimeAsync(7_999)
        expect(posted).toEqual([])
        await vi.advanceTimersByTimeAsync(1)
        expect(await first.done).toBe("failed")
        expect(await second.done).toBe("sent")
        expect(posted.map((one) => one.body)).toEqual(["Second"])
    })

    it("does not wait for the comments of another item", async () => {
        const { write } = start()
        post.mockImplementationOnce(lost)
        await write(written("First"))
        const other = await write(written("Other", { item: "/api/v1/projects/ATL/items/i2" }))
        expect(await other.done).toBe("sent")
    })
})

describe("trying again", () => {
    it("sends once when the person asks, without automatic tries", async () => {
        const { outbox, id, row } = await failed(written("Hello"))
        post.mockImplementation(lost)
        await expect(outbox.retry(id)).rejects.toThrow("cannot be reached")
        await vi.advanceTimersByTimeAsync(60_000)
        expect(post).toHaveBeenCalledTimes(1)
        expect(row(id)?.state).toBe("failed")
    })

    it("does not post a comment that did arrive", async () => {
        const { store, outbox, id } = await failed(written(" Hello "))
        there = [saved(11, "Hello")]
        await outbox.retry(id)
        expect(post).not.toHaveBeenCalled()
        expect(await store.list()).toEqual([])
    })

    it("knows a comment with only files by the text kam gives it", async () => {
        upload.uploadFile.mockResolvedValue("f1")
        const { outbox, id } = await failed(
            written("", { attachments: [{ name: "a", file: file("a") }] }),
        )
        there = [saved(11, "Attached 1 file.")]
        await outbox.retry(id)
        expect(post).not.toHaveBeenCalled()
    })

    it.each([
        ["is older", saved(10, "Hello")],
        ["is by someone else", saved(11, "Hello", { author: { id: "p2", name: "Bo" } })],
        ["is in another thread", saved(11, "Hello", { replyTo: 4 })],
        ["says something else", saved(11, "Hello you")],
    ])("posts it when the same text there %s", async (_, other) => {
        const { outbox, id } = await failed(written("Hello"))
        there = [other]
        await outbox.retry(id)
        expect(posted).toHaveLength(1)
    })

    it("looks for a reply in its own thread, however old that is", async () => {
        const { outbox, id } = await failed(written("Yes", { replyTo: 5, thread: 4 }))
        there = [saved(11, "Yes", { replyTo: 4 })]
        read.mockClear()
        await outbox.retry(id)
        expect(read).toHaveBeenCalledWith({ key: "ATL", item: "i1", before: 5 })
        expect(post).not.toHaveBeenCalled()
    })

    it("does not take one comment for two with the same text", async () => {
        const { write } = start()
        post.mockImplementationOnce(async () => void there.push(saved(11, "+1")))
        post.mockImplementationOnce(lost)
        const first = await write(written("+1"))
        const second = await write(written("+1"))
        await vi.advanceTimersByTimeAsync(3_000)
        expect([await first.done, await second.done]).toEqual(["sent", "sent"])
        // The second was lost on its way, so it is posted although the first one shows the same text.
        expect(post).toHaveBeenCalledTimes(3)
    })

    it("reads the newest comment before posting when the list was not there yet", async () => {
        there = [saved(20, "Hello")]
        const { outbox, id, row } = await failed(written("Hello", { after: null }))
        expect(row(id)?.after).toBe(20)
        await outbox.retry(id)
        expect(posted).toHaveLength(1)
    })
})
